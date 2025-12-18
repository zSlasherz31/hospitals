package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"hospitals/internal/adapter/osm"
	"hospitals/internal/adapter/osrm"
	"hospitals/internal/config"
	"hospitals/internal/domain"
	"hospitals/internal/service"
	"hospitals/internal/transport/httpserver/handlers"
	"hospitals/internal/transport/httpserver/router"
	"hospitals/pkg/cache"
)

func Run() {
	l := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg := config.Load()

	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		l.Error("Не удалось подключиться к Redis", "ошибка", err)
		os.Exit(1)
	}

	geoCache := cache.NewRedisCache[[]*domain.Settlement](rdb, cfg.CacheTTL)
	matrixCache := cache.NewRedisCache[map[int64]map[int64]float64](rdb, cfg.CacheTTL)

	osmBase := osm.NewOSMClient(cfg)
	osmSvc := osm.NewCachedOSMClient(osmBase, geoCache, l)

	osrmBase := osrm.NewOSRMClient(cfg, l)
	osrmSvc := osrm.NewCachedOSRMClient(osrmBase, matrixCache, l)

	optimizer := service.NewOptimizer(osmSvc, osrmSvc, cfg, l)

	handler := handlers.NewOptimizerHandler(optimizer)
	mux := router.NewRouter(handler)

	srv := &http.Server{
		Addr:         cfg.HTTPServerPort,
		Handler:      mux,
		ReadTimeout:  cfg.RequestTimeout,
		WriteTimeout: cfg.RequestTimeout,
	}

	go func() {
		l.Info("Сервер запускается", "порт", cfg.HTTPServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			l.Error("Ошибка сервера", "ошибка", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	l.Info("Остановка сервера...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		l.Error("Принудительная остановка сервера", "ошибка", err)
	} else {
		l.Info("Сервер остановлен корректно")
	}
}
