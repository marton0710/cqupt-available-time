// Command server 启动重邮课表和没课约服务。
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"cqupt-kebiao-go/frontend"
	"cqupt-kebiao-go/internal/config"
	"cqupt-kebiao-go/internal/handler"
	"cqupt-kebiao-go/internal/jwzx"
	"cqupt-kebiao-go/internal/repo"
	"cqupt-kebiao-go/internal/router"
	"cqupt-kebiao-go/internal/service"
)

// main 将启动和关闭过程中遇到的不可恢复错误报告给进程管理器。
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run 建立数据库连接并启动 HTTP 服务，收到退出信号后先停止接收请求，
// 再等待后台刷新结束并关闭数据库连接池。
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.AdjustmentsError != nil {
		log.Printf("调休配置未加载: %v", cfg.AdjustmentsError)
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return errors.New("无法连接 PostgreSQL，请检查 DATABASE_URL 和数据库状态")
	}
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()
	pool.SetMaxOpenConns(16)
	client, err := jwzx.New(cfg.Proxy)
	if err != nil {
		return err
	}
	defer client.Close()
	cache, err := repo.NewCurriculum(db)
	if err != nil {
		return err
	}
	curriculum := service.NewCurriculum(cache, client, cfg)
	defer curriculum.Close()
	routes := router.New(handler.New(curriculum), frontend.Handler(), cfg.DocsEnabled)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := &http.Server{
		Addr: cfg.Address, Handler: routes,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second,
	}
	// 优雅关停超时后强制断开剩余连接，让请求上下文在释放依赖前取消。
	defer server.Close()
	done := make(chan error, 1)
	go func() {
		log.Printf("课表与没课约服务监听 %s", cfg.Address)
		done <- server.ListenAndServe()
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
