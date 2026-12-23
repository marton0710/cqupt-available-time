package availability

import (
	"slices"
	"testing"
	"time"

	"cqupt-kebiao-go/internal/schedule"
)

func TestWeek(t *testing.T) {
	monday := time.Date(2026, 9, 7, 0, 0, 0, 0, schedule.Shanghai)
	data := &schedule.Schedule{Week1Monday: monday, Instances: []schedule.Course{
		{Date: "2026-09-07", Type: "自修", Periods: []int{2}},
		{Date: "2026-09-07", Type: "冲突", Conflicts: []schedule.Course{
			{Type: "补课", Periods: []int{1, 2}},
			{Type: "考试", StartTime: "08:30", EndTime: "10:15"},
		}},
		{Date: "2026-09-13", Type: "考试", StartTime: "19:30", EndTime: "21:30", Periods: []int{9, 10}},
		{Date: "2026-09-14", Type: "常规", Periods: []int{5, 6}},
	}}
	r := Week(data, monday)
	if r.Error != "" || !slices.Equal(r.Busy[0], []int{1, 2}) || !slices.Equal(r.Busy[6], []int{9, 10, 11}) {
		t.Fatalf("时间边界、跨周过滤、去重或连堂判断错误 %+v", r)
	}
	if Week(data, monday.AddDate(1, 0, 0)).Error == "" {
		t.Fatal("跨学期旧缓存被视为空闲")
	}
	data.Instances = []schedule.Course{{Date: "2026-09-07", Type: "考试"}}
	if Week(data, monday).Error == "" {
		t.Fatal("未知的考试时间被视为空闲")
	}
}
