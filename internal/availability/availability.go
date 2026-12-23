// Package availability 将学期课表转换为所选自然周的占用节次。
package availability

import (
	"time"

	"cqupt-kebiao-go/internal/schedule"
)

// Result 按周一至周日记录占用节次。Error 非空时整行不可用于判断空闲。
type Result struct {
	ID    string   `json:"student_id"`
	Busy  [7][]int `json:"busy"`
	Error string   `json:"error,omitempty"`
}

// Week 以北京时间周一零点为起点提取一周的课程及考试，按节次去重。
// 若日期超出学期范围或日程无法识别，返回带有错误原因的结果。
func Week(s *schedule.Schedule, monday time.Time) Result {
	result := Result{ID: s.StudentID}
	week := int(monday.Sub(s.Week1Monday)/(7*24*time.Hour)) + 1
	// 防止跨学期的旧缓存被推断为整周无课。
	last := 22
	for _, c := range s.Instances {
		last = max(last, c.Week)
	}
	if week < 0 || week > last {
		result.Error = "所选日期超出当前学期"
		return result
	}
	var busy [7][12]bool
	for _, c := range s.Instances {
		date, err := time.ParseInLocation(time.DateOnly, c.Date, schedule.Shanghai)
		if err != nil {
			result.Error = "无法识别课表日期"
			return result
		}
		day := int(date.Sub(monday) / (24 * time.Hour))
		if day < 0 || day >= 7 {
			continue
		}
		if !mark(&busy[day], c) {
			result.Error = "无法识别课程或考试时间"
			return result
		}
	}
	for day, slots := range busy {
		result.Busy[day] = []int{}
		for i, taken := range slots {
			if taken {
				result.Busy[day] = append(result.Busy[day], i+1)
			}
		}
	}
	return result
}

// mark 标记一天内的占用，冲突项逐条展开，考试同时按节次和实际时间判断。
// 无法确定占用范围时返回 false。
func mark(slots *[12]bool, c schedule.Course) bool {
	if len(c.Conflicts) > 0 {
		for _, entry := range c.Conflicts {
			if !mark(slots, entry) {
				return false
			}
		}
		return true
	}
	// 课程按节次，考试还要考虑实际时间与其他节次相交的情况。
	for _, p := range c.Periods {
		if p < 1 || p > 12 {
			return false
		}
		slots[p-1] = true
	}
	if c.Type != "考试" && len(c.Periods) > 0 {
		return true
	}
	start, err1 := time.Parse("15:04", c.StartTime)
	end, err2 := time.Parse("15:04", c.EndTime)
	if err1 != nil || err2 != nil || !start.Before(end) {
		return len(c.Periods) > 0
	}
	begin, finish := start.Format("15:04"), end.Format("15:04")
	for i := range slots {
		from, to := schedule.PeriodTime(i + 1)
		if begin < to && finish > from {
			slots[i] = true
		}
	}
	return true
}
