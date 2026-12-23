package schedule

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

var (
	identityRE    = regexp.MustCompile(`(?:^|[^\p{L}\d_])([Ll\d]\d{9})\s*([\p{Han}·]+)$`)
	termRE        = regexp.MustCompile(`(\d{4}-\d{4})\s*学年\s*(\d)\s*学期`)
	consecutiveRE = regexp.MustCompile(`([348])节连上`)
)

// Parse 校验页头学号、姓名和学期，按 opts 合并课程、调停课及考试安排。
// 有效空课表返回空的日程列表，身份不符或无法解析时返回错误，避免误判为空闲。
func Parse(id string, pages Pages, opts Options) (*Schedule, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(pages.Timetable))
	if err != nil {
		return nil, err
	}
	head := doc.Find("#head")
	s := &Schedule{Instances: []Course{}}
	for _, item := range head.Find("li").EachIter() {
		if m := identityRE.FindStringSubmatch(strings.TrimSpace(item.Text())); m != nil {
			s.StudentID, s.StudentName = strings.ToUpper(m[1]), m[2]
			break
		}
	}
	if s.StudentID == "" || !strings.EqualFold(s.StudentID, id) {
		return nil, errors.New("无法确认课表的学号和姓名")
	}
	term := termRE.FindStringSubmatch(head.Text())
	if term == nil {
		return nil, errors.New("无法识别课表学年学期")
	}
	s.AcademicYear, s.Semester = term[1], term[2]
	if !pages.FetchedAt.IsZero() {
		local := pages.FetchedAt.In(Shanghai)
		s.UpdatedAt = &local
	}
	if opts.NextMonday.IsZero() {
		s.Week1Monday, err = firstMonday(head.Text(), term[1], term[2], pages.FetchedAt)
		if err != nil {
			return nil, err
		}
	} else {
		y, m, d := opts.NextMonday.Date()
		s.Week1Monday = time.Date(y, m, d, 0, 0, 0, 0, Shanghai)
	}

	if err := s.lessons(doc.Find("#stuPanel table").First()); err != nil {
		return nil, err
	}
	if err := s.changes(doc.Find("#kbStuTabs-ttk table").First()); err != nil {
		return nil, err
	}
	s.removeOverlappingStudy()
	if opts.NextMonday.IsZero() {
		if err := s.exams(pages.Exams, false); err != nil {
			return nil, err
		}
		if err := s.exams(pages.Makeups, true); err != nil {
			return nil, err
		}
		s.holidays(opts.Holidays)
	}
	s.mergeConflicts()
	return s, nil
}

// lessons 从课表首列读取节次，其余各列依次对应周一到周日。非空单元格无法识别时返回错误。
func (s *Schedule) lessons(table *goquery.Selection) error {
	rows := table.Find("tr")
	if rows.Length() == 0 {
		return errors.New("缺少学生课表表格")
	}
	for _, row := range rows.EachIter() {
		cols := row.ChildrenFiltered("th,td")
		periodText := strings.TrimSpace(cols.First().Text())
		periods := numbers(periodText, 1, 12)
		if !strings.Contains(periodText, "节") || len(periods) == 0 {
			if row.Find(".kbTd").Length() > 0 {
				return errors.New("无法识别课程节次")
			}
			continue
		}
		for day, col := range cols.EachIter() {
			if day == 0 {
				continue
			}
			blocks := col.Find(".kbTd")
			if blocks.Length() == 0 && strings.TrimSpace(col.Text()) != "" {
				return errors.New("无法识别课表单元格")
			}
			for _, block := range blocks.EachIter() {
				if day > 7 {
					return errors.New("课程时间超出范围")
				}
				c, weeks, err := lesson(block, periods)
				if err != nil {
					return err
				}
				c.Day = day
				s.addLessons(c, weeks)
			}
		}
	}
	return nil
}

// lesson 解析一个课程块并返回课程和上课周次。连堂标记从行首节次起重新计算占用节次。
func lesson(block *goquery.Selection, periods []int) (Course, []int, error) {
	c := Course{Type: "常规", Periods: periods}
	var lines []string
	for n := range block.Get(0).Descendants() {
		if n.Type != html.TextNode {
			continue
		}
		for _, line := range strings.Split(n.Data, "\n") {
			line = strings.TrimSpace(line)
			if line == "自修" {
				c.Type = "自修"
				continue
			}
			if m := consecutiveRE.FindStringSubmatch(line); m != nil {
				count, _ := strconv.Atoi(m[1])
				if periods[0]+count-1 > 12 {
					return c, nil, errors.New("连堂节次超出范围")
				}
				c.Periods = make([]int, count)
				for i := range count {
					c.Periods[i] = periods[0] + i
				}
				line = strings.TrimSpace(strings.ReplaceAll(line, m[0], ""))
			}
			if line != "" {
				lines = append(lines, line)
			}
		}
	}
	if len(lines) < 4 {
		return c, nil, errors.New("课表课程信息不完整")
	}
	id, name, ok := strings.Cut(lines[1], "-")
	if !ok || strings.TrimSpace(name) == "" {
		return c, nil, errors.New("无法识别课程名称")
	}
	c.ClassID, c.CourseID, c.Course = &lines[0], &id, strings.TrimSpace(name)
	c.Location = strings.TrimSpace(strings.TrimPrefix(lines[2], "地点："))
	c.WeekStr = lines[3]
	weeks := numbers(c.WeekStr, 0, 30)
	if len(weeks) == 0 {
		return c, nil, errors.New("无法识别上课周次")
	}
	c.readTeacher(strings.Join(lines[4:], " "))
	return c, weeks, nil
}

// readTeacher 从课程尾部提取教师、修读类型和学分，保留外文姓名中的空格并过滤查询链接文字。
func (c *Course) readTeacher(text string) {
	var names []string
	var kind, credit string
	for _, part := range strings.Fields(text) {
		switch {
		case slices.Contains([]string{"必修", "选修", "限选", "任选"}, part):
			kind = part
		case strings.Contains(part, "学分"):
			credit = strings.TrimSuffix(part, "学分")
			if strings.HasPrefix(credit, ".") {
				credit = "0" + credit
			}
		case kind == "" && credit == "" && !strings.Contains(part, "名单") && !strings.Contains(part, "查询"):
			names = append(names, part)
		}
	}
	c.CourseType, c.Credit = &kind, &credit
	c.Teacher = strings.Join(names, " ")
	if c.Teacher == "" {
		c.Teacher = "未知教师"
	}
}

// cells 按列读取当前行的直接子单元格，保留空列以免字段错位。
func cells(row *goquery.Selection) []string {
	return row.ChildrenFiltered("td").Map(func(_ int, cell *goquery.Selection) string {
		return strings.TrimSpace(cell.Text())
	})
}
