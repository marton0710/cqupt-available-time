package schedule

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	weekRE   = regexp.MustCompile(`今天是第\s*(\d+)\s*周`)
	rangeRE  = regexp.MustCompile(`(\d+)(?:\s*[-~—至]\s*(\d+))?`)
	periodRE = regexp.MustCompile(`第\s*([\d\s,，、~—至-]+)节`)
)

// weekday 返回校历中的星期编号，周一为 1，周日为 7。
func weekday(t time.Time) int {
	return (int(t.Weekday())+6)%7 + 1
}

// firstMonday 根据页头周次和抓取时间推算第一周周一，抓取时间未知时使用当前时间。
// 页头缺少周次时，按学期取九月或次年三月的首个周一。
func firstMonday(head, year, term string, fetched time.Time) (time.Time, error) {
	if m := weekRE.FindStringSubmatch(head); m != nil {
		week, err := strconv.Atoi(m[1])
		if err != nil || week > 30 {
			return time.Time{}, errors.New("无法识别当前教学周")
		}
		if fetched.IsZero() {
			fetched = time.Now()
		}
		local := fetched.In(Shanghai)
		y, month, d := local.Date()
		return time.Date(y, month, d+1-weekday(local)-7*(week-1), 0, 0, 0, 0, Shanghai), nil
	}
	y, _ := strconv.Atoi(year[:4])
	month := time.September
	if term == "2" {
		y++
		month = time.March
	} else if term != "1" {
		return time.Time{}, errors.New("无法推导学期开始日期")
	}
	first := time.Date(y, month, 1, 0, 0, 0, 0, Shanghai)
	return first.AddDate(0, 0, (8-weekday(first))%7), nil
}

// date 将教学周和星期编号换算为 YYYY-MM-DD 日期，第 0 周指开学前一周。
func (s *Schedule) date(week, day int) string {
	return s.Week1Monday.AddDate(0, 0, 7*(week-1)+day-1).Format(time.DateOnly)
}

// numbers 展开周次或节次范围，按单双周筛选区间后返回升序去重的编号。
// 范围倒置或超出闭区间 [lo, hi] 时返回 nil。
func numbers(text string, lo, hi int) []int {
	var values []int
	odd, even := strings.Contains(text, "单"), strings.Contains(text, "双")
	for _, match := range rangeRE.FindAllStringSubmatch(text, -1) {
		a, err := strconv.Atoi(match[1])
		if err != nil || a < lo || a > hi {
			return nil
		}
		b := a
		if match[2] != "" {
			b, err = strconv.Atoi(match[2])
			if err != nil || b < a || b > hi {
				return nil
			}
		}
		for n := a; n <= b; n++ {
			if a != b && (odd && n%2 == 0 || even && n%2 == 1) {
				continue
			}
			values = append(values, n)
		}
	}
	slices.Sort(values)
	return slices.Compact(values)
}

var times = [][2]string{
	{"08:00", "08:45"}, {"08:55", "09:40"}, {"10:15", "11:00"}, {"11:10", "11:55"},
	{"14:00", "14:45"}, {"14:55", "15:40"}, {"16:15", "17:00"}, {"17:10", "17:55"},
	{"19:00", "19:45"}, {"19:55", "20:40"}, {"20:50", "21:35"}, {"21:45", "22:30"},
}

// PeriodTime 返回第 1 至 12 节的标准起止时间，格式为 HH:mm。超出范围时返回两个空串。
func PeriodTime(period int) (start, end string) {
	if period < 1 || period > len(times) {
		return "", ""
	}
	return times[period-1][0], times[period-1][1]
}

// setTimes 根据非空、升序的节次设置起止时间。三节连上且跨大课间时提前 20 分钟结束。
func (c *Course) setTimes() {
	first, last := c.Periods[0], c.Periods[len(c.Periods)-1]
	c.StartTime, _ = PeriodTime(first)
	_, c.EndTime = PeriodTime(last)
	if last-first == 2 && (first <= 2 || first == 5 || first == 6) {
		end, _ := time.Parse("15:04", c.EndTime)
		c.EndTime = end.Add(-20 * time.Minute).Format("15:04")
	}
}

// addLessons 将同一课程按教学周展开，为每次课填写日期和起止时间后追加到课表。
func (s *Schedule) addLessons(c Course, weeks []int) {
	c.setTimes()
	for _, w := range weeks {
		c.Week, c.Date = w, s.date(w, c.Day)
		s.Instances = append(s.Instances, c)
	}
}
