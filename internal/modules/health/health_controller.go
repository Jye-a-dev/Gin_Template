package health

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/your-org/gin_template/internal/common/utils"
)

// StatusData represents the health check payload.
type StatusData struct {
	Status      string `json:"status" example:"ok"`
	Uptime      string `json:"uptime" example:"12.345s"`
	Environment string `json:"environment" example:"development"`
	Timestamp   string `json:"timestamp" example:"2026-01-01T00:00:00Z"`
}

// Controller handles health check requests.
type Controller struct {
	startedAt   time.Time
	environment string
}

// NewController creates a new health Controller.
func NewController(environment string) *Controller {
	return &Controller{
		startedAt:   time.Now().UTC(),
		environment: environment,
	}
}

// Check returns the current health status of the service.
//
//	@Summary		Health check
//	@Description	Returns service health status, uptime, and environment
//	@Tags			Health
//	@Produce		json
//	@Success		200	{object}	utils.APIResponse{data=StatusData}
//	@Router			/health [get]
func (ctrl *Controller) Check(c *gin.Context) {
	now := time.Now().UTC()
	data := StatusData{
		Status:      "ok",
		Uptime:      now.Sub(ctrl.startedAt).Round(time.Millisecond).String(),
		Environment: ctrl.environment,
		Timestamp:   now.Format(time.RFC3339),
	}

	utils.Success(c, http.StatusOK, data, "Service is healthy")
}
