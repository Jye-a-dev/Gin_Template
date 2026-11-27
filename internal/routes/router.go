package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/your-org/gin_template/internal/common/utils"
	"github.com/your-org/gin_template/internal/config"
	exampleroutes "github.com/your-org/gin_template/internal/modules/example/routes"
	"github.com/your-org/gin_template/internal/modules/health"
)

// Register mounts all API route groups and fallback handlers.
func Register(r *gin.Engine, cfg *config.Config) {
	api := r.Group(cfg.APIPrefix)
	{
		health.RegisterRoutes(api, cfg.AppEnv)
		exampleroutes.RegisterRoutes(api)
	}

	r.NoRoute(func(c *gin.Context) {
		utils.Error(c, http.StatusNotFound, "Route not found", nil)
	})
}
