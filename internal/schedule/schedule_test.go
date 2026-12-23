package schedule

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

const testID = "L000000001"

func pagesWith(rows string) Pages {
	return Pages{
		Timetable: `<div id="head"><ul><li>2026-2027学年1学期 学生课表&gt;&gt;l000000001测试同学</li></ul>今天是第 2 周 星期 1</div>
		<div id="stuPanel"><table><tr><th>星期</th></tr>` + rows + `</table></div>`,
		Exams:     `<div id="head">2026-2027学年1学期</div>`,
		Makeups:   "没有找到该学号补考安排信息",
		FetchedAt: time.Date(2026, 9, 13, 18, 0, 0, 0, time.UTC),
	}
}

func row(cols ...string) string {
	return "<tr><td>" + strings.Join(cols, "</td><td>") + "</td></tr>"
}

func block(name, weeks string) string {
	return `<div class="kbTd"><b>教学班1</b><br>101-` + name + `<br>地点：A101<br>` + weeks + `<br>John Doe 必修 .5学分 <a>查询名单</a></div>`
}

func mustParse(t *testing.T, p Pages, opts Options) *Schedule {
	t.Helper()
	s, err := Parse(testID, p, opts)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestValidEmptySchedule(t *testing.T) {
	p := pagesWith("")
	s := mustParse(t, p, Options{})
	if s.StudentID != testID || s.StudentName != "测试同学" || s.Semester != "1" || s.AcademicYear != "2026-2027" {
		t.Fatal(s)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"week_1_monday":"2026-09-07T00:00:00"`, `"updated_at":"2026-09-14T02:00:00+08:00"`, `"instances":[]`} {
		if !strings.Contains(string(b), field) {
			t.Fatalf("missing %s in %s", field, b)
		}
	}
	p.FetchedAt = time.Time{}
	p.Timetable = strings.ReplaceAll(p.Timetable, "今天是第 2 周 星期 1", "")
	s = mustParse(t, p, Options{})
	if s.UpdatedAt != nil || s.Week1Monday.Format(time.DateOnly) != "2026-09-07" {
		t.Fatal(s)
	}
}

func TestMalformedPagesNeverMeanFree(t *testing.T) {
	for name, change := range map[string]func(*Pages){
		"wrong id": func(p *Pages) { p.Timetable = strings.ReplaceAll(p.Timetable, "l000000001", "0000000002") },
		"name outside header": func(p *Pages) {
			p.Timetable = strings.ReplaceAll(p.Timetable, "测试同学", "") + "<li>L000000001测试同学</li>"
		},
		"no term":       func(p *Pages) { p.Timetable = strings.ReplaceAll(p.Timetable, "2026-2027学年1学期", "") },
		"no table":      func(p *Pages) { p.Timetable = strings.ReplaceAll(p.Timetable, "stuPanel", "unknown") },
		"broken lesson": func(p *Pages) { *p = pagesWith(row("1-2节", block("测试课", "待定"))) },
		"unknown cell":  func(p *Pages) { *p = pagesWith(row("1-2节", "<div>无法识别的课程</div>")) },
		"bad period":    func(p *Pages) { *p = pagesWith(row("11-12节", block("测试课", "1周<br>3节连上"))) },
		"bad exams":     func(p *Pages) { p.Exams = "登录" },
		"bad makeups": func(p *Pages) {
			p.Makeups = "<table>" + row("", "", "", "", "测试", "20260901", "待定", "A", "1") + "</table>"
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := pagesWith("")
			change(&p)
			if s, err := Parse(testID, p, Options{}); err == nil || s != nil {
				t.Fatalf("got %v, %v", s, err)
			}
		})
	}
}

func TestWeekPatternsAndNextTerm(t *testing.T) {
	p := pagesWith(row("第1-2节", "", block("英语", "1-4单周<br>3节连上")+block("体育", "1-4双周")))
	p.Exams, p.Makeups = "", ""
	first := time.Date(2027, 3, 8, 0, 0, 0, 0, time.UTC)
	s := mustParse(t, p, Options{NextMonday: first, Holidays: map[string]Holiday{"假日": {Suspend: []string{"2027-03-09"}}}})
	if len(s.Instances) != 4 {
		t.Fatal(s.Instances)
	}
	c := s.Instances[0]
	if c.Course != "英语" || c.Date != "2027-03-09" || c.Day != 2 || !slices.Equal(c.Periods, []int{1, 2, 3}) || c.StartTime != "08:00" || c.EndTime != "10:40" || *c.Credit != "0.5" || c.Teacher != "John Doe" || *c.CourseType != "必修" {
		t.Fatal(c)
	}
	if s.Instances[1].Course != "体育" || s.Instances[1].Week != 2 || s.Instances[1].EndTime != "09:40" {
		t.Fatal(s.Instances[1])
	}
}

func TestChangesPrecedeStudyFiltering(t *testing.T) {
	p := pagesWith(row("1-2节", block("数学", "1-2周")+block("英语", "1-3周<br>自修")))
	p.Timetable += `<div id="kbStuTabs-ttk"><table>` +
		row("", "", "停课", "", "数学", "", "1周", "星期1第1-2节", "", "", "") +
		row("", "", "代课", "", "数学", "老师", "", "", "2周星期1第1-2节", "B201", "代课教师") +
		row("", "", "补课", "", "物理", "老师", "", "", "3周星期1第1-2、5-6节", "B201", "") +
		"</table></div>"
	cs := mustParse(t, p, Options{}).Instances
	if len(cs) != 4 || cs[0].Type != "自修" || cs[1].Type != "代课" || cs[1].Location != "A101" || cs[1].Teacher != "代课教师" || cs[2].Type != "补课" || cs[3].StartTime != "14:00" {
		t.Fatal(cs)
	}
}

func TestExamsAndConflicts(t *testing.T) {
	p := pagesWith(row("第1-2节", block("数学", "1周")))
	p.Exams += "<table>" + row("序号", "学号") + row("", "", "", "期末", "", "英语", "第1周", "1", "7:50-09:50", "A", "8") + "</table>"
	p.Makeups = "<table>" + row("", "", "", "", "201-化学", "20260831", "第1-2节", "A", "2") + row("", "", "", "", "201-化学", "20260824", "07:50-09:50", "A", "1") + "</table>"
	cs := mustParse(t, p, Options{}).Instances
	if len(cs) != 3 || cs[0].Date != "2026-08-24" || cs[1].Week != 0 || cs[1].Course != "【补考】化学" || cs[1].EndTime != "09:40" {
		t.Fatal(cs)
	}
	c := cs[2]
	if c.Type != "冲突" || c.CourseID == nil || c.Course != "数学 / 【期末】英语" || len(c.Conflicts) != 2 || c.StartTime != "07:50" || c.EndTime != "09:50" || c.Description == nil || !strings.Contains(*c.Description, "【期末】英语") {
		t.Fatal(c)
	}
	p.Exams = strings.ReplaceAll(p.Exams, "1学期", "2学期")
	cs = mustParse(t, p, Options{}).Instances
	if len(cs) != 3 || cs[2].Type != "常规" {
		t.Fatal(cs)
	}
}

func TestHolidayMappingReplacesTargetAndSuspendsSource(t *testing.T) {
	p := pagesWith(row("第5-6节", block("数学", "1周"), block("英语", "2周")))
	opts := Options{Holidays: map[string]Holiday{"假期": {Suspend: []string{"2026-09-07"}, Mapping: map[string]string{"2026-09-15": "2026-09-07"}}}}
	cs := mustParse(t, p, opts).Instances
	if len(cs) != 1 || cs[0].Course != "数学" || cs[0].Day != 2 || cs[0].Week != 2 || cs[0].Date != "2026-09-15" || cs[0].Description == nil {
		t.Fatal(cs)
	}
	opts.Holidays["假期"].Mapping["2026-09-15"] = "2026-09-08"
	if got := mustParse(t, p, opts).Instances; len(got) != 0 {
		t.Fatal(got)
	}
}
