// Package config 负责启动时加载数据库、教务代理、学期和节假日配置。
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"cqupt-kebiao-go/internal/schedule"
	"github.com/joho/godotenv"
)

// Config 保存启动配置。调休文件读取失败时由 AdjustmentsError 记录原因。
type Config struct {
	Address, DatabaseURL, Proxy string
	DocsEnabled                 bool
	MaxAge                      time.Duration
	Options                     schedule.Options
	AdjustmentsError            error
}

// Load 优先从启动目录读取配置，找不到 config.json 时改用可执行文件所在目录。
// 已设置的环境变量优先于 .env，未启用下学期时 NextMonday 保持零值。
func Load() (Config, error) {
	root := "."
	if _, err := os.Stat("config.json"); errors.Is(err, os.ErrNotExist) {
		exe, err := os.Executable()
		if err != nil {
			return Config{}, err
		}
		root = filepath.Dir(exe)
	}
	if err := godotenv.Load(filepath.Join(root, ".env")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, errors.New("无法读取 .env")
	}
	cfg := Config{
		Address:     os.Getenv("LISTEN_ADDR"),
		DatabaseURL: strings.Replace(os.Getenv("DATABASE_URL"), "postgresql+asyncpg://", "postgresql://", 1),
		Proxy:       os.Getenv("KEBIAO_REQUEST_PROXY"),
		DocsEnabled: strings.EqualFold(strings.TrimSpace(os.Getenv("DOCS_ENABLED")), "true"),
		MaxAge:      5 * time.Second,
	}
	if cfg.Address == "" {
		cfg.Address = ":8080"
	}
	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = "postgresql://postgres:postgres@localhost:5432/cqupt_kebiao"
	}
	if raw := os.Getenv("CACHE_MAX_AGE_SECONDS"); raw != "" {
		n, err := strconv.ParseUint(raw, 10, 32)
		if err != nil {
			return cfg, errors.New("CACHE_MAX_AGE_SECONDS 应为非负整数")
		}
		cfg.MaxAge = time.Duration(n) * time.Second
	}
	var settings struct {
		Next struct {
			Enabled bool   `json:"enabled"`
			Monday  string `json:"week_1_monday"`
		} `json:"next_curriculum"`
	}
	raw, err := os.ReadFile(filepath.Join(root, "config.json"))
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(raw, &settings); err != nil {
		return cfg, fmt.Errorf("config.json: %w", err)
	}
	if settings.Next.Enabled {
		cfg.Options.NextMonday, err = time.ParseInLocation(time.DateOnly, settings.Next.Monday, schedule.Shanghai)
		if err != nil || cfg.Options.NextMonday.Weekday() != time.Monday {
			return cfg, errors.New("week_1_monday 应为 YYYY-MM-DD 格式的周一日期")
		}
	}
	path := os.Getenv("ADJUSTMENTS_PATH")
	if path == "" {
		path = "adjustments.json"
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, path)
	}
	cfg.Options.Holidays, cfg.AdjustmentsError = holidays(path)
	return cfg, nil
}

// holidays 读取按节假日名称分组的停课日期和调课映射，拒绝空值及非对象 JSON。
func holidays(path string) (map[string]schedule.Holiday, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var result map[string]schedule.Holiday
	if json.Unmarshal(data, &result) != nil || result == nil {
		return nil, errors.New("调休配置文件无效")
	}
	return result, nil
}
