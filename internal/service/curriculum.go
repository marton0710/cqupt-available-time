// Package service 编排课表查询、缓存刷新和批量空闲筛查。
package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"cqupt-kebiao-go/internal/config"
	"cqupt-kebiao-go/internal/model"
	"cqupt-kebiao-go/internal/schedule"
)

// Cache 只提供查询流程需要的缓存读写操作。
type Cache interface {
	Load(context.Context, string, bool) (model.CurriculumCache, error)
	Save(context.Context, *schedule.Schedule, schedule.Pages, bool) error
}

// PageSource 从教务系统获取本学期或下学期的原始页面。
type PageSource interface {
	Fetch(context.Context, string, bool) (schedule.Pages, error)
}

// Curriculum 负责读取缓存和刷新教务数据。并发查询同一学号的同类课表时共享一次抓取。
type Curriculum struct {
	cache          Cache
	source         PageSource
	maxAge         time.Duration
	opts           schedule.Options
	adjustmentsErr error
	flights        singleflight.Group
	lifecycle      sync.RWMutex
	background     sync.WaitGroup
	ctx            context.Context
	stop           context.CancelFunc
}

// NewCurriculum 注入缓存仓库和教务客户端。仅保留查课需要的配置。
func NewCurriculum(cache Cache, source PageSource, cfg config.Config) *Curriculum {
	ctx, stop := context.WithCancel(context.Background())
	return &Curriculum{
		cache: cache, source: source, maxAge: cfg.MaxAge, opts: cfg.Options, adjustmentsErr: cfg.AdjustmentsError,
		ctx: ctx, stop: stop,
	}
}

// NextEnabled 报告是否已配置下学期公示课表。
func (s *Curriculum) NextEnabled() bool { return !s.opts.NextMonday.IsZero() }

// Adjustments 返回与解析器共用的调休规则及其加载状态。
func (s *Curriculum) Adjustments() (map[string]schedule.Holiday, error) {
	return s.opts.Holidays, s.adjustmentsErr
}

// Close 停止接收查询并取消抓取，等待在途查询和后台刷新退出后才能关闭依赖。
func (s *Curriculum) Close() {
	s.stop()
	// 先等已有的 Get 结束，确保 Wait 期间不会再登记后台任务。
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()
	s.background.Wait()
}

// Get 按标准化学号查询本学期课表。next 为 true 时查询下学期公示页。
// 缓存可解析时立即返回，过期则同时在后台刷新。缓存缺失或无效时等待抓取结果。
func (s *Curriculum) Get(ctx context.Context, id string, next bool) (*schedule.Schedule, error) {
	s.lifecycle.RLock()
	defer s.lifecycle.RUnlock()
	if err := s.ctx.Err(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	opts := s.opts
	key := id
	if next {
		if !s.NextEnabled() {
			return nil, errors.New("未配置下学期第一周周一")
		}
		key += ":next"
	} else {
		opts.NextMonday = time.Time{}
	}
	row, err := s.cache.Load(ctx, id, next)
	if err != nil {
		return nil, errors.New("课表缓存读取失败")
	}
	var cached *schedule.Schedule
	pages := row.Pages(next)
	if pages.Timetable != "" && (next || pages.Exams != "" && pages.Makeups != "") {
		if data, err := schedule.Parse(id, pages, opts); err == nil {
			if !row.Stale(next, time.Now().Add(-s.maxAge)) {
				return data, nil
			}
			cached = data
		}
	}

	// 共享抓取不依赖首个请求的生命周期。单个调用方取消不影响其他等待者。
	result := s.flights.DoChan(key, func() (any, error) {
		refreshCtx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
		defer cancel()
		return s.refresh(refreshCtx, id, next, opts)
	})
	if cached == nil {
		select {
		case r := <-result:
			if r.Err != nil {
				return nil, r.Err
			}
			return r.Val.(*schedule.Schedule), nil
		case <-ctx.Done():
		}
	}
	s.background.Go(func() { <-result })
	return cached, ctx.Err()
}

// refresh 抓取并解析课表，只有全部页面通过校验后才写入缓存。
func (s *Curriculum) refresh(ctx context.Context, id string, next bool, opts schedule.Options) (*schedule.Schedule, error) {
	pages, err := s.source.Fetch(ctx, id, next)
	if err != nil {
		return nil, errors.New("教务在线请求失败")
	}
	data, err := schedule.Parse(id, pages, opts)
	if err != nil {
		return nil, err
	}
	if err := s.cache.Save(ctx, data, pages, next); err != nil {
		return nil, errors.New("课表缓存写入失败")
	}
	return data, nil
}
