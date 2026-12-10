package http

import (
	"cloud-allocator/internal/infrastructure/http/health"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func Run(ctx context.Context, addr string) (chan struct{}, func(context.Context)) {
	e := gin.Default()

	health := health.HealthController{}
	health.Register(e)

	srv := http.Server{
		Addr:              addr,
		Handler:           e,
		ReadHeaderTimeout: 5 * time.Second,
	}

	closed := make(chan struct{})

	go func() {
		defer close(closed)
		slog.Info("Running server", "address", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server exit with error", "error", err)
		}
	}()

	return closed, func(ctx context.Context) {
		if err := srv.Shutdown(ctx); err != nil {
			slog.Error("Server shutdown with error", "error", err)
		}
	}
}
