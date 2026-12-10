package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthController struct {
}

func (controller *HealthController) Register(e *gin.Engine) {
	g := e.Group("health/")

	g.GET("", controller.Health)
}

func (controller *HealthController) Health(c *gin.Context) {
	c.Status(http.StatusOK)
}
