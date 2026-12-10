package http

import (
	"cloud-allocator/internal/infrastructure/http/health"
	"log/slog"

	"github.com/gin-gonic/gin"
)

func Run(addr string) error {
	e := gin.Default()

	health := health.HealthController{}

	health.Register(e)

	slog.Info("Running server", "address", addr)
	return e.Run(addr)
}
