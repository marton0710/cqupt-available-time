package repo

import (
	"fmt"
	"os"
	"testing"
	"time"

	"cqupt-kebiao-go/internal/model"
	"cqupt-kebiao-go/internal/schedule"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 仅使用明确指定的测试库。隔离的 schema 和测试数据随事务一并回滚。
func TestPostgresCache(t *testing.T) {
	dsn := os.Getenv("KEBIAO_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("未设置 KEBIAO_TEST_DATABASE_URL")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal("连接测试数据库失败")
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	tx := db.WithContext(t.Context()).Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	exec := func(sql string) {
		t.Helper()
		if err := tx.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	ns := fmt.Sprintf("kebiao_test_%d", time.Now().UnixNano())
	exec("CREATE SCHEMA " + ns)
	exec("SET LOCAL search_path TO " + ns)
	if _, err := NewCurriculum(tx); err != nil {
		t.Fatal(err)
	}

	// 还原旧版单主键结构和未知学期数据，然后重复升级，检验幂等性。
	exec(`ALTER TABLE student_curriculum_cache
		DROP CONSTRAINT student_curriculum_cache_pkey,
		DROP COLUMN academic_year, DROP COLUMN semester,
		DROP COLUMN next_kebiao_html, DROP COLUMN next_kebiao_fetched_at,
		ADD CONSTRAINT legacy_pk PRIMARY KEY (student_id)`)
	exec(`INSERT INTO student_curriculum_cache (student_id,student_name,kebiao_html,ksap_html,ksapbk_html)
		VALUES ('L000000001','测试同学','旧课表','旧考试','旧补考')`)
	if _, err := NewCurriculum(tx); err != nil {
		t.Fatal(err)
	}
	repo, err := NewCurriculum(tx)
	if err != nil {
		t.Fatal(err)
	}
	const student = "L000000001"
	load := func(next bool) model.CurriculumCache {
		t.Helper()
		row, err := repo.Load(t.Context(), student, next)
		if err != nil {
			t.Fatal(err)
		}
		return row
	}
	if old := load(false); old.AcademicYear != "0000-0000" || old.Semester != 0 || old.Timetable != "旧课表" || !old.FetchedAt.IsZero() {
		t.Fatalf("旧缓存迁移异常: %+v", old)
	}

	data := &schedule.Schedule{StudentID: student, StudentName: "测试同学", AcademicYear: "2026-2027", Semester: "1"}
	stamp := time.Now().UTC().Truncate(time.Microsecond)
	pages := schedule.Pages{FetchedAt: stamp, Exams: "考试", Makeups: "补考"}
	save := func(timetable string, next bool) {
		t.Helper()
		pages.Timetable = timetable
		if err := repo.Save(t.Context(), data, pages, next); err != nil {
			t.Fatal(err)
		}
	}
	save("正式", false)
	save("公示", true)
	save("更新后的正式", false)
	if row := load(true); row.Next != "公示" || !row.NextAt.Equal(stamp) {
		t.Fatal("正式课表覆盖了公示页")
	}
	data.Semester = "2"
	save("下一学期公示", true)
	if row := load(true); row.Next != "下一学期公示" || row.Semester != 2 {
		t.Fatal("未读取最新公示页")
	}
	if row := load(false); row.Timetable != "更新后的正式" || row.Semester != 1 ||
		row.Exams != pages.Exams || row.Makeups != pages.Makeups || row.Stale(false, stamp) {
		t.Fatalf("正式课表与公示页未隔离: %+v", row)
	}
}
