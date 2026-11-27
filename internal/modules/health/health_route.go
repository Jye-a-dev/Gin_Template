package health

import "github.com/gin-gonic/gin"

// RegisterRoutes mounts health endpoints on the provided router group.
func RegisterRoutes(rg *gin.RouterGroup, environment string) {
	ctrl := NewController(environment)
	rg.GET("/health", ctrl.Check)
}
