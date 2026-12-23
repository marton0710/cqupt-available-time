package schedule

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// mergeConflicts 按实际日期合并节次重叠的日程，再按开始时间排序。
// 补考的周次固定为 0，使用日期可以区分不同周的同一星期几。
func (s *Schedule) mergeConflicts() {
	// 相同节次保留原顺序，使早到场的考试不会覆盖课程代码、教学班等字段。
	first := func(c Course) int {
		if len(c.Periods) == 0 {
			return 0
		}
		return c.Periods[0]
	}
	slices.SortStableFunc(s.Instances, func(a, b Course) int {
		return cmp.Or(strings.Compare(a.Date, b.Date), cmp.Compare(first(a), first(b)))
	})
	out := s.Instances[:0]
next:
	for _, c := range s.Instances {
		for i := len(out) - 1; i >= 0 && out[i].Date == c.Date; i-- {
			if overlap(out[i].Periods, c.Periods) {
				out[i].merge(c)
				continue next
			}
		}
		out = append(out, c)
	}
	slices.SortStableFunc(out, func(a, b Course) int {
		return cmp.Or(strings.Compare(a.Date, b.Date), strings.Compare(a.StartTime, b.StartTime))
	})
	s.Instances = out
}

// merge 保留冲突双方的原始日程，并以节次并集和最宽时间范围更新汇总项。
func (c *Course) merge(other Course) {
	if len(c.Conflicts) == 0 {
		c.Conflicts = []Course{*c}
		c.Type = "冲突"
	}
	c.Conflicts = append(c.Conflicts, other)
	c.StartTime = min(c.StartTime, other.StartTime)
	c.EndTime = max(c.EndTime, other.EndTime)
	c.Periods = slices.Concat(c.Periods, other.Periods)
	slices.Sort(c.Periods)
	c.Periods = slices.Compact(c.Periods)
	if !slices.Contains(strings.Split(c.Course, " / "), other.Course) {
		c.Course += " / " + other.Course
	}
	if other.Teacher != "" && !slices.Contains(strings.Split(c.Teacher, " / "), other.Teacher) {
		c.Teacher += " / " + other.Teacher
	}
	var detail strings.Builder
	detail.WriteString("【冲突详情】")
	for index, item := range c.Conflicts {
		fmt.Fprintf(&detail, `\n# %d\n课程：%s\n教师：%s\n时间：%s - %s\n日期：%s\n地点：%s\n`,
			index+1, item.Course, item.Teacher, item.StartTime, item.EndTime, item.Date, item.Location)
	}
	c.Description = new(detail.String())
}
