package app

import (
	"log/slog"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/your-org/gin_template/internal/common/middlewares"
	"github.com/your-org/gin_template/internal/common/swagger"
	"github.com/your-org/gin_template/internal/config"
	"github.com/your-org/gin_template/internal/routes"
)

// New initializes and configures the Gin engine with middlewares, Swagger, and routes.
func New(cfg *config.Config, logger *slog.Logger) *gin.Engine {
	if strings.EqualFold(cfg.AppEnv, "production") {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(
		middlewares.RequestID(),
		middlewares.SecurityHeaders(),
		middlewares.RequestLogger(logger),
		middlewares.RecoveryAndErrorHandler(logger),
		buildCORS(cfg.CORSOrigin),
		middlewares.RateLimiter(20, 40),
	)

	swagger.Register(r, cfg.SwaggerPath)
	routes.Register(r, cfg)

	return r
}

func buildCORS(origin string) gin.HandlerFunc {
	corsCfg := cors.Config{
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}

	if origin == "*" || origin == "" {
		corsCfg.AllowAllOrigins = true
	} else {
		origins := strings.Split(origin, ",")
		for i := range origins {
			origins[i] = strings.TrimSpace(origins[i])
		}
		corsCfg.AllowOrigins = origins
		corsCfg.AllowCredentials = true
	}

	return cors.New(corsCfg)
}
