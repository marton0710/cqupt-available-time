// Package schedule 将教务在线页面解析为课表查询和空闲筛查共用的日程。
package schedule

import (
	"encoding/json"
	"time"
)

// Shanghai 是校历和上课时间使用的东八区时区。
var Shanghai = time.FixedZone("Asia/Shanghai", 8*60*60)

// Pages 保存同一学生的课表、考试和补考页面。FetchedAt 为课表抓取时间，零值表示未知。
type Pages struct {
	Timetable, Exams, Makeups string
	FetchedAt                 time.Time
}

// Holiday 记录停课日期及调休映射。Mapping 的键是补课日期，值是原上课日期。
type Holiday struct {
	Suspend []string          `json:"days_suspend"`
	Mapping map[string]string `json:"days_mapping"`
}

// Options 控制课表解析。NextMonday 为零时按本学期处理并应用 Holidays；
// 指定下学期第一周周一时只解析公示课表，跳过考试和节假日调整。
type Options struct {
	NextMonday time.Time
	Holidays   map[string]Holiday
}

// Schedule 表示一名学生一个学期的课表，Instances 按日期和开始时间排序。
type Schedule struct {
	StudentID    string     `json:"student_id"`
	StudentName  string     `json:"student_name"`
	AcademicYear string     `json:"academic_year"`
	Semester     string     `json:"semester"`
	Week1Monday  time.Time  `json:"week_1_monday"`
	UpdatedAt    *time.Time `json:"updated_at"`
	Instances    []Course   `json:"instances"`
}

// MarshalJSON 沿用原接口的时间格式。第一周周一不带时区，抓取时间带时区，未知时为 null。
func (s Schedule) MarshalJSON() ([]byte, error) {
	type plain Schedule
	return json.Marshal(struct {
		plain
		Monday string `json:"week_1_monday"`
	}{plain(s), s.Week1Monday.Format("2006-01-02T15:04:05")})
}

// Course 表示某天的一次课程或考试。发生节次冲突时，Conflicts 保留每项的原始安排。
type Course struct {
	Course      string   `json:"course"`
	CourseID    *string  `json:"course_id"`
	ClassID     *string  `json:"class_id"`
	CourseType  *string  `json:"course_type"`
	Credit      *string  `json:"credit"`
	Teacher     string   `json:"teacher"`
	Week        int      `json:"week"`
	WeekStr     string   `json:"week_str"`
	Day         int      `json:"day"`
	Periods     []int    `json:"periods"`
	Date        string   `json:"date"`
	StartTime   string   `json:"start_time"`
	EndTime     string   `json:"end_time"`
	Location    string   `json:"location"`
	Description *string  `json:"description"`
	Conflicts   []Course `json:"conflicts"`
	Type        string   `json:"type"`
}
