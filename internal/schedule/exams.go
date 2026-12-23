package schedule

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var clockRE = regexp.MustCompile(`\d{1,2}:\d{2}`)

var examSlots = map[string][]int{
	"07:50-09:50": {1, 2}, "10:10-12:10": {3, 4}, "13:50-15:50": {5, 6},
	"16:10-18:10": {7, 8}, "19:30-21:30": {9, 10},
}

// examTimes 解析考试起止时间和节次。只给节次时使用校历时间，只给时刻时尝试匹配标准考段。
// 非标准考段保留实际时刻，供空闲筛查按时间判断。
func (c *Course) examTimes(text string) error {
	if m := periodRE.FindStringSubmatch(text); m != nil {
		c.Periods = numbers(m[1], 1, 12)
		if len(c.Periods) == 0 {
			return errors.New("考试节次超出范围")
		}
	}
	times := clockRE.FindAllString(strings.ReplaceAll(text, "：", ":"), 2)
	if len(times) == 0 && len(c.Periods) > 0 {
		c.setTimes()
		return nil
	}
	if len(times) != 2 {
		return errors.New("无法识别考试时间")
	}
	start, e1 := time.Parse("15:04", times[0])
	end, e2 := time.Parse("15:04", times[1])
	if e1 != nil || e2 != nil || !end.After(start) {
		return errors.New("考试时间无效")
	}
	c.StartTime, c.EndTime = start.Format("15:04"), end.Format("15:04")
	if c.Periods == nil {
		c.Periods = append([]int{}, examSlots[c.StartTime+"-"+c.EndTime]...)
	}
	return nil
}

// exams 将考试安排追加到课表。普通考试仅收录同学期记录，补考按页面日期收录，不限学期。
func (s *Schedule) exams(page string, makeup bool) error {
	if makeup && strings.Contains(page, "没有找到该学号补考安排信息") {
		return nil
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		return err
	}
	term := termRE.FindStringSubmatch(doc.Find("#head").Text())
	table := doc.Find("table").First()
	if makeup {
		if table.Length() == 0 && term == nil {
			return errors.New("无法识别补考安排页面")
		}
	} else {
		if term == nil {
			return errors.New("无法识别考试安排学期")
		}
		if s.AcademicYear != term[1] || s.Semester != term[2] {
			return nil
		}
	}

	for _, row := range table.Find("tbody tr").EachIter() {
		col := cells(row)
		// 部分表头直接使用 td，HTML 解析器会自动将它包在 tbody 中。
		if len(col) <= 1 || col[0] == "序号" || slices.Contains(col, "学号") {
			continue
		}
		c := Course{Type: "考试", Teacher: "未知"}
		var detail string
		if makeup {
			if len(col) < 9 {
				return errors.New("补考信息不完整")
			}
			date, err := time.ParseInLocation("20060102", col[5], Shanghai)
			if err != nil {
				return errors.New("补考日期无效")
			}
			c.Date, c.Day = date.Format(time.DateOnly), weekday(date)
			c.Course = "【补考】" + col[4][strings.LastIndex(col[4], "-")+1:]
			c.Location = col[7] + " " + col[8]
			detail = col[6]
		} else {
			if len(col) < 11 {
				return errors.New("考试信息不完整")
			}
			w, d := numbers(col[6], 1, 30), numbers(col[7], 1, 7)
			if len(w) != 1 || len(d) != 1 {
				return errors.New("无法识别考试周次和星期")
			}
			c.Week, c.Day = w[0], d[0]
			c.Date = s.date(c.Week, c.Day)
			c.Course = "【" + col[3] + "】" + col[5]
			c.Location = col[9] + " " + col[10]
			detail = col[8]
		}
		if err := c.examTimes(detail); err != nil {
			return err
		}
		s.Instances = append(s.Instances, c)
	}
	return nil
}
