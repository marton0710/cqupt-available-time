package config

import (
	"os"
	"testing"
	"time"
)

func TestDocsEnabled(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("config.json", []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	for raw, want := range map[string]bool{"": false, "false": false, "invalid": false, "true": true, " TRUE ": true} {
		t.Setenv("DOCS_ENABLED", raw)
		cfg, err := Load()
		if err != nil || cfg.DocsEnabled != want {
			t.Fatalf("DOCS_ENABLED=%q 得到 %t, %v，预期 %t", raw, cfg.DocsEnabled, err, want)
		}
	}
}

func TestLoad(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "postgresql+asyncpg://localhost/test")
	t.Setenv("CACHE_MAX_AGE_SECONDS", "120")
	t.Setenv("ADJUSTMENTS_PATH", "custom.json")
	write := func(file, text string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("config.json", `{"next_curriculum":{"enabled":true,"week_1_monday":"2026-09-07"}}`)
	write("custom.json", `{"测试":{"days_suspend":["2026-09-09"]}}`)
	cfg, err := Load()
	if err != nil || cfg.AdjustmentsError != nil || cfg.DatabaseURL != "postgresql://localhost/test" || cfg.MaxAge != 2*time.Minute ||
		cfg.Options.NextMonday.Weekday() != time.Monday || len(cfg.Options.Holidays["测试"].Suspend) != 1 {
		t.Fatal("环境变量或配置文件未生效", err)
	}
	write("custom.json", `[]`)
	if cfg, err := Load(); err != nil || cfg.AdjustmentsError == nil {
		t.Error("无效调休配置未记录")
	}
	write("config.json", `{"next_curriculum":{"enabled":true,"week_1_monday":"2026-09-08"}}`)
	if _, err := Load(); err == nil {
		t.Error("错误地接受了周二作为第一周周一")
	}
	t.Setenv("CACHE_MAX_AGE_SECONDS", "-1")
	if _, err := Load(); err == nil {
		t.Error("错误地接受了负数缓存时间")
	}
}
