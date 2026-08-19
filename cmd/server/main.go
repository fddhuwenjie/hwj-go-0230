package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/seqflow/internal/config"
	"github.com/example/seqflow/internal/logging"
	"github.com/example/seqflow/internal/repository/sqlite"
	"github.com/example/seqflow/internal/service"
	httpserver "github.com/example/seqflow/internal/http"
)

func main() {
	logger := logging.NewJSONLogger(os.Stdout)
	cfg := config.Load()

	logger.Info("starting server", "port", cfg.Port, "db_path", cfg.DBPath)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 初始化数据库
	db, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		logger.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := sqlite.Migrate(db); err != nil {
		logger.Error("failed to migrate database", "error", err)
		os.Exit(1)
	}

	// 初始化仓储和服务
	repos := sqlite.NewRepositories(db)
	svc := service.NewService(repos, db, logger)

	// 启动后台任务 worker
	bgCtx, bgCancel := context.WithCancel(ctx)
	defer bgCancel()
	worker := service.NewBackgroundWorker(svc, logger)
	go worker.Run(bgCtx)

	// 构建 HTTP 服务器
	handler := httpserver.NewHandler(svc, logger)
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 优雅关闭
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("HTTP server listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server error", "error", err)
			cancel()
		}
	}()

	<-stop
	logger.Info("shutting down server")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
	bgCancel()
	logger.Info("server stopped")
}
