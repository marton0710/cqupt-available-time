package schedule

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var changeRE = regexp.MustCompile(`^(.*?)星期\s*([1-7])\s*第\s*([\d\s,，、~—至-]+)节`)

// overlap 判断两组节次是否有交集，任一组为空时返回 false。
func overlap(a, b []int) bool {
	for _, p := range a {
		if slices.Contains(b, p) {
			return true
		}
	}
	return false
}

// changes 按表格顺序应用停课、补课和代课。停课按课程名匹配，代课沿用原教室。
// 已识别的调停课记录缺少必要字段或时间无效时返回错误。
func (s *Schedule) changes(table *goquery.Selection) error {
	for _, row := range table.Find("tr").EachIter() {
		col := cells(row)
		if len(col) < 3 || (col[2] != "停课" && col[2] != "补课" && col[2] != "代课") {
			continue
		}
		if len(col) < 11 || col[4] == "" {
			return errors.New("调停课信息不完整")
		}
		kind, name := col[2], col[4]
		detail := col[8]
		if kind == "停课" {
			detail = col[7]
		}
		m := changeRE.FindStringSubmatch(detail)
		if m == nil {
			return errors.New("无法识别调停课时间")
		}
		weekText := m[1]
		if kind == "停课" {
			weekText = col[6]
		}
		weeks := numbers(weekText, 0, 30)
		day, _ := strconv.Atoi(m[2])
		periods := numbers(m[3], 1, 12)
		if len(weeks) == 0 || len(periods) == 0 {
			return errors.New("调停课周次或节次超出范围")
		}

		teacher, location := col[5], col[9]
		if kind == "代课" && col[10] != "" {
			teacher = col[10]
		}
		if kind != "补课" {
			s.Instances = slices.DeleteFunc(s.Instances, func(c Course) bool {
				if c.Day != day || !slices.Contains(weeks, c.Week) || !overlap(c.Periods, periods) {
					return false
				}
				if kind == "停课" {
					return strings.Contains(c.Course, name)
				}
				if c.Type == "常规" && c.Location != "" {
					location = c.Location
				}
				return c.Type == "常规"
			})
		}
		if kind == "停课" {
			continue
		}
		// “1-2、5-6节”是两次课，不能把中间的空档占掉。
		for _, part := range strings.FieldsFunc(m[3], func(r rune) bool { return strings.ContainsRune(",，、", r) }) {
			p := numbers(part, 1, 12)
			if len(p) == 0 {
				return errors.New("无法识别调停课节次")
			}
			s.addLessons(Course{Course: name, Type: kind, Day: day, Periods: p, Teacher: teacher, Location: location, Credit: new("0.0")}, weeks)
		}
	}
	return nil
}

// removeOverlappingStudy 在调停课处理后，剔除与到课安排占用同日同节的自修。
func (s *Schedule) removeOverlappingStudy() {
	occupied := map[string][]int{}
	for _, c := range s.Instances {
		if c.Type != "自修" {
			occupied[c.Date] = append(occupied[c.Date], c.Periods...)
		}
	}
	s.Instances = slices.DeleteFunc(s.Instances, func(c Course) bool {
		return c.Type == "自修" && overlap(c.Periods, occupied[c.Date])
	})
}

// holidays 先从原课表复制调休安排，再清空停课日和补课日，最后写入补课日程。
// 所有映射均读取调整前的日程，避免多次调休相互影响。
func (s *Schedule) holidays(rules map[string]Holiday) {
	remove := map[string]bool{}
	var copies []Course
	for _, rule := range rules {
		for _, date := range rule.Suspend {
			remove[date] = true
		}
		for target, source := range rule.Mapping {
			date, err := time.ParseInLocation(time.DateOnly, target, Shanghai)
			if err != nil {
				continue
			}
			// 当源日期整天没课时，目标日期同样应当清空。
			remove[target] = true
			for _, c := range s.Instances {
				if c.Date != source {
					continue
				}
				c.Date, c.Day, c.Type = target, weekday(date), "常规"
				days := int(date.Sub(s.Week1Monday) / (24 * time.Hour))
				c.Week = (days-c.Day+1)/7 + 1
				c.Description = new("【调休补课】由 " + source + " 调至此处")
				copies = append(copies, c)
			}
		}
	}
	s.Instances = slices.DeleteFunc(s.Instances, func(c Course) bool { return remove[c.Date] })
	s.Instances = append(s.Instances, copies...)
}
