// Package repo 封装 PostgreSQL 缓存访问和旧表迁移。
package repo

import (
	"context"
	_ "embed"
	"errors"
	"strconv"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"cqupt-kebiao-go/internal/model"
	"cqupt-kebiao-go/internal/schedule"
)

//go:embed schema.sql
var schemaSQL string

// Curriculum 读写学生课表缓存。连接池由调用方持有。
type Curriculum struct{ db *gorm.DB }

// NewCurriculum 初始化缓存表，兼容旧版仅以学号为主键的表。
func NewCurriculum(db *gorm.DB) (*Curriculum, error) {
	if err := db.Exec(schemaSQL).Error; err != nil {
		return nil, errors.New("课表缓存表初始化失败，请检查数据库权限和表结构")
	}
	return &Curriculum{db: db}, nil
}

// query 只选择本次请求所需的列，避免同一行的公示页和正式课表相互覆盖。
func (p *Curriculum) query(ctx context.Context, next bool) *gorm.DB {
	cols := []string{"student_id", "academic_year", "semester", "student_name", "updated_at"}
	if next {
		cols = append(cols, "next_kebiao_html", "next_kebiao_fetched_at")
	} else {
		cols = append(cols, "kebiao_html", "kebiao_fetched_at", "ksap_html", "ksap_fetched_at", "ksapbk_html", "ksapbk_fetched_at")
	}
	return p.db.WithContext(ctx).Select(cols)
}

// Load 取有姓名且所需页面均非 NULL 的最新学期记录。未命中时返回零值和 nil。
func (p *Curriculum) Load(ctx context.Context, id string, next bool) (model.CurriculumCache, error) {
	q := p.query(ctx, next).Where("student_id = ? AND btrim(student_name) <> ''", id)
	if next {
		q = q.Where("next_kebiao_html IS NOT NULL")
	} else {
		q = q.Where("kebiao_html IS NOT NULL AND ksap_html IS NOT NULL AND ksapbk_html IS NOT NULL")
	}
	var row model.CurriculumCache
	err := q.Order("academic_year DESC, semester DESC").Limit(1).Find(&row).Error
	return row, err
}

// Save 以学号、学年和学期为联合主键，原子写入已校验的页面及抓取时间。
func (p *Curriculum) Save(ctx context.Context, data *schedule.Schedule, pages schedule.Pages, next bool) error {
	term, err := strconv.ParseInt(data.Semester, 10, 16)
	if err != nil {
		return err
	}
	row := model.CurriculumCache{
		StudentID: data.StudentID, StudentName: data.StudentName,
		AcademicYear: data.AcademicYear, Semester: int16(term),
	}
	if next {
		row.Next, row.NextAt = pages.Timetable, pages.FetchedAt
	} else {
		row.Timetable, row.FetchedAt = pages.Timetable, pages.FetchedAt
		row.Exams, row.ExamsAt = pages.Exams, pages.FetchedAt
		row.Makeups, row.MakeupsAt = pages.Makeups, pages.FetchedAt
	}
	return p.query(ctx, next).Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error
}
