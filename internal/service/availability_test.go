package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"cqupt-kebiao-go/internal/model"
	"cqupt-kebiao-go/internal/schedule"
)

func TestAvailabilityOrderAndCancellation(t *testing.T) {
	var calls atomic.Int32
	svc, _ := setup(t, model.CurriculumCache{}, func(ctx context.Context, id string, next bool) (schedule.Pages, error) {
		calls.Add(1)
		if id == "0000000000" {
			return schedule.Pages{}, errors.New("查询失败")
		}
		return validPages(ctx, id, next)
	})
	ids := []string{student, "0000000000", student, "L000000002"}
	monday := time.Date(2026, 9, 7, 0, 0, 0, 0, schedule.Shanghai)
	results, err := svc.Availability(t.Context(), ids, monday)
	if err != nil || len(results) != 3 || results[0].ID != student || results[0].Error != "" ||
		results[1].ID != "0000000000" || results[1].Error == "" || results[2].ID != "L000000002" || calls.Load() != 3 {
		t.Fatalf("重复学号、顺序或失败隔离异常: %+v %v", results, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	results, err = svc.Availability(ctx, ids, monday)
	if !errors.Is(err, context.Canceled) || results != nil || calls.Load() != 3 {
		t.Fatal("取消后继续查询或返回了未完成的结果")
	}
}
