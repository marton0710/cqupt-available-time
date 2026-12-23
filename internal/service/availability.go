package service

import (
	"context"
	"time"

	"golang.org/x/sync/errgroup"

	"cqupt-kebiao-go/internal/availability"
)

// Availability 按规范化学号去重，按首次出现的顺序返回本周占用节次。
// 单人查课失败只标记该行，调用方取消时丢弃未完成的整批结果。
func (s *Curriculum) Availability(ctx context.Context, ids []string, monday time.Time) ([]availability.Result, error) {
	seen := make(map[string]bool, len(ids))
	results := make([]availability.Result, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			results = append(results, availability.Result{ID: id})
		}
	}
	var workers errgroup.Group
	workers.SetLimit(6)
	for i := range results {
		if ctx.Err() != nil {
			break
		}
		workers.Go(func() error {
			id := results[i].ID
			data, err := s.Get(ctx, id, false)
			if err != nil || data == nil || data.StudentID != id {
				results[i].Error = "课表获取失败"
			} else {
				results[i] = availability.Week(data, monday)
			}
			return nil
		})
	}
	_ = workers.Wait()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return results, nil
}
