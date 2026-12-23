// Package model 定义数据库表与 Go 字段的映射。
package model

import (
	"time"

	"cqupt-kebiao-go/internal/schedule"
)

// CurriculumCache 以学号、学年和学期为联合主键，同一行可同时保存正式课表和公示页。
type CurriculumCache struct {
	StudentID    string `gorm:"primaryKey"`
	AcademicYear string `gorm:"primaryKey"`
	Semester     int16  `gorm:"primaryKey;autoIncrement:false"`
	StudentName  string
	Timetable    string    `gorm:"column:kebiao_html"`
	FetchedAt    time.Time `gorm:"column:kebiao_fetched_at"`
	Exams        string    `gorm:"column:ksap_html"`
	ExamsAt      time.Time `gorm:"column:ksap_fetched_at"`
	Makeups      string    `gorm:"column:ksapbk_html"`
	MakeupsAt    time.Time `gorm:"column:ksapbk_fetched_at"`
	Next         string    `gorm:"column:next_kebiao_html"`
	NextAt       time.Time `gorm:"column:next_kebiao_fetched_at"`
	UpdatedAt    time.Time
}

// TableName 将 GORM 模型映射到原服务的缓存表。
func (CurriculumCache) TableName() string { return "student_curriculum_cache" }

// Pages 还原解析所需的页面，使用课表页的抓取时间作为教学周推算基准。
func (r CurriculumCache) Pages(next bool) schedule.Pages {
	if next {
		return schedule.Pages{Timetable: r.Next, FetchedAt: r.NextAt}
	}
	return schedule.Pages{Timetable: r.Timetable, FetchedAt: r.FetchedAt, Exams: r.Exams, Makeups: r.Makeups}
}

// Stale 在任一所需页面缺少抓取时间或早于 cutoff 时返回 true。
func (r CurriculumCache) Stale(next bool, cutoff time.Time) bool {
	if next {
		return r.NextAt.Before(cutoff)
	}
	return r.FetchedAt.Before(cutoff) || r.ExamsAt.Before(cutoff) || r.MakeupsAt.Before(cutoff)
}
