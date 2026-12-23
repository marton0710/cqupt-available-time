package calendar

import (
	"time"

	"cqupt-kebiao-go/internal/schedule"
)

type entry struct {
	Name     string `json:"name"`
	Begin    string `json:"begin"`
	End      string `json:"end"`
	Location string `json:"location"`
	Teacher  string `json:"teacher"`
}

// Overview 根据上海本地时间返回当前、今天和明天的课程，周日自动跨周。
// 开学前一周记为第 0 周，再往前记为 -1。
func Overview(s *schedule.Schedule, now time.Time) map[string]any {
	today, tomorrow := now.Format(time.DateOnly), now.AddDate(0, 0, 1).Format(time.DateOnly)
	clock := now.Format("15:04")
	week := int(now.Sub(s.Week1Monday)/(7*24*time.Hour)) + 1
	if now.Before(s.Week1Monday) {
		week = 0
		if now.Before(s.Week1Monday.AddDate(0, 0, -7)) {
			week = -1
		}
	}
	current, first, second := []entry{}, []entry{}, []entry{}
	for _, c := range s.Instances {
		item := entry{c.Course, c.StartTime, c.EndTime, c.Location, c.Teacher}
		switch c.Date {
		case today:
			first = append(first, item)
			if c.StartTime <= clock && clock <= c.EndTime {
				current = append(current, item)
			}
		case tomorrow:
			second = append(second, item)
		}
	}
	return map[string]any{"nowWeek": week, "currentCourses": current, "todayCourses": first, "tomorrowCourses": second}
}
