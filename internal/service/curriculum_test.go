package service

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"cqupt-kebiao-go/internal/config"
	"cqupt-kebiao-go/internal/model"
	"cqupt-kebiao-go/internal/schedule"
)

const (
	student = "L000000001"
	table   = `<div id="head"><ul><li>2026-2027学年1学期 学生课表&gt;&gt;L000000001测试同学</li></ul></div>
<div id="stuPanel"><table><tr><th>星期</th></tr></table></div>`
	exams   = `<div id="head">2026-2027学年1学期</div>`
	makeups = "没有找到该学号补考安排信息"
)

type testCache struct {
	row    model.CurriculumCache
	writes chan schedule.Pages
}

func (c *testCache) Load(context.Context, string, bool) (model.CurriculumCache, error) {
	return c.row, nil
}

func (c *testCache) Save(_ context.Context, _ *schedule.Schedule, pages schedule.Pages, _ bool) error {
	c.writes <- pages
	return nil
}

type fetchFunc func(ctx context.Context, id string, next bool) (schedule.Pages, error)

func (f fetchFunc) Fetch(ctx context.Context, id string, next bool) (schedule.Pages, error) {
	return f(ctx, id, next)
}

func setup(t *testing.T, row model.CurriculumCache, fetch fetchFunc) (*Curriculum, *testCache) {
	t.Helper()
	cache := &testCache{row: row, writes: make(chan schedule.Pages, 10)}
	svc := NewCurriculum(cache, fetch, config.Config{
		MaxAge:  time.Hour,
		Options: schedule.Options{NextMonday: time.Date(2026, 9, 14, 0, 0, 0, 0, schedule.Shanghai)},
	})
	t.Cleanup(svc.Close)
	return svc, cache
}

func validPages(_ context.Context, id string, next bool) (schedule.Pages, error) {
	pages := schedule.Pages{Timetable: strings.Replace(table, student, id, 1), FetchedAt: time.Now()}
	if !next {
		pages.Exams, pages.Makeups = exams, makeups
	}
	return pages, nil
}

func TestBadCacheReplacedOnlyAfterValidation(t *testing.T) {
	now := time.Now()
	bad := strings.Replace(table, student, "L000000002", 1)
	s, cache := setup(t, model.CurriculumCache{
		Timetable: bad, Exams: exams, Makeups: makeups, Next: bad,
		FetchedAt: now, ExamsAt: now, MakeupsAt: now, NextAt: now,
	}, validPages)
	for _, next := range []bool{false, true} {
		data, err := s.Get(t.Context(), student, next)
		if err != nil {
			t.Fatal(err)
		}
		if data.StudentID != student || len(data.Instances) != 0 || data.Week1Monday.Equal(s.opts.NextMonday) != next {
			t.Fatalf("unexpected schedule for next=%t: %+v", next, data)
		}
		select {
		case pages := <-cache.writes:
			if pages.Timetable != table || !pages.FetchedAt.Equal(*data.UpdatedAt) ||
				next && (pages.Exams != "" || pages.Makeups != "") ||
				!next && (pages.Exams != exams || pages.Makeups != makeups) {
				t.Errorf("incomplete cache write for next=%t", next)
			}
		default:
			t.Fatal("missing cache write")
		}
	}
}

func TestFailedOrInvalidPageDoesNotWrite(t *testing.T) {
	for _, fetch := range []fetchFunc{
		func(context.Context, string, bool) (schedule.Pages, error) {
			return schedule.Pages{}, errors.New("上游错误")
		},
		func(ctx context.Context, _ string, next bool) (schedule.Pages, error) {
			return validPages(ctx, "L000000002", next)
		},
	} {
		s, cache := setup(t, model.CurriculumCache{}, fetch)
		for _, next := range []bool{true, false} {
			got, err := s.Get(t.Context(), student, next)
			if err == nil || got != nil || len(cache.writes) != 0 {
				t.Fatal("无效页面被返回或写入缓存")
			}
		}
	}
}

func TestStaleCoalescesRefresh(t *testing.T) {
	now := time.Now()
	row := model.CurriculumCache{
		Timetable: table, Exams: exams, Makeups: makeups, Next: table,
		FetchedAt: now, ExamsAt: now, NextAt: now,
		// Missing makeup timestamp alone should trigger a current-term refresh.
	}
	release := make(chan struct{})
	var requests atomic.Int32
	s, cache := setup(t, row, func(ctx context.Context, id string, next bool) (schedule.Pages, error) {
		requests.Add(1)
		select {
		case <-release:
			return validPages(ctx, id, next)
		case <-ctx.Done():
			return schedule.Pages{}, ctx.Err()
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	for _, next := range []bool{true, false, false} {
		data, err := s.Get(ctx, student, next)
		if err != nil || data.UpdatedAt == nil || !data.UpdatedAt.Equal(now) {
			t.Fatalf("cache should be served immediately: %v", err)
		}
	}
	close(release)
	s.background.Wait()
	if len(cache.writes) != 1 || requests.Load() != 1 {
		t.Fatalf("writes=%d, requests=%d", len(cache.writes), requests.Load())
	}
}

func TestCanceledCallerLeavesRefreshRunning(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	s, cache := setup(t, model.CurriculumCache{}, func(ctx context.Context, id string, next bool) (schedule.Pages, error) {
		close(started)
		select {
		case <-release:
			return validPages(ctx, id, next)
		case <-ctx.Done():
			return schedule.Pages{}, ctx.Err()
		}
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := s.Get(ctx, student, false)
		done <- err
	}()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("取消查询返回 %v", err)
	}
	close(release)
	s.background.Wait()
	if len(cache.writes) != 1 {
		t.Fatal("单个请求取消后，共享刷新未正常写入缓存")
	}
}

func TestCloseDuringLookup(t *testing.T) {
	started := make(chan struct{})
	s, cache := setup(t, model.CurriculumCache{}, func(ctx context.Context, _ string, _ bool) (schedule.Pages, error) {
		close(started)
		<-ctx.Done()
		return schedule.Pages{}, ctx.Err()
	})
	done := make(chan error, 1)
	go func() {
		_, err := s.Get(t.Context(), student, false)
		done <- err
	}()
	<-started
	s.Close()
	if err := <-done; err == nil || len(cache.writes) != 0 {
		t.Fatal("关停时仍返回或保存了未完成的课表")
	}
	if _, err := s.Get(t.Context(), student, false); !errors.Is(err, context.Canceled) {
		t.Fatalf("关停后仍接受查询，返回 %v", err)
	}
}
