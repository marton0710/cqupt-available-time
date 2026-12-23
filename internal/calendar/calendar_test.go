package calendar

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"cqupt-kebiao-go/internal/schedule"
)

func TestOverviewAndICS(t *testing.T) {
	start := time.Date(2026, 9, 7, 0, 0, 0, 0, schedule.Shanghai)
	s := &schedule.Schedule{Week1Monday: start, Instances: []schedule.Course{
		{Date: "2026-09-13", Course: strings.Repeat("测试", 24) + ",课程\n备注", Type: "常规", StartTime: "19:00", EndTime: "20:40"},
		{Date: "2026-09-14", Course: "补考", Type: "考试", StartTime: "08:00", EndTime: "09:40"},
	}}
	view := Overview(s, start.AddDate(0, 0, 6).Add(20*time.Hour))
	if view["nowWeek"] != 1 || len(view["currentCourses"].([]entry)) != 1 || len(view["tomorrowCourses"].([]entry)) != 1 {
		t.Fatal("周日跨周预告失败")
	}
	raw := string(ICS(s, []int{30, 10}))
	for _, line := range strings.Split(raw, "\r\n") {
		if len(line) > 75 || !utf8.ValidString(line) {
			t.Fatalf("日历折行错误 %q", line)
		}
	}
	if strings.Count(raw, "BEGIN:VALARM") != 4 || !strings.Contains(strings.ReplaceAll(raw, "\r\n ", ""), `\,课程\n备注`) {
		t.Fatal("双提醒或文本转义错误")
	}
}
