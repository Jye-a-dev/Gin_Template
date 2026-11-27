package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/your-org/gin_template/internal/modules/example/controllers"
	"github.com/your-org/gin_template/internal/modules/example/services"
)

// RegisterRoutes mounts example CRUD endpoints on the provided router group.
func RegisterRoutes(rg *gin.RouterGroup) {
	svc := services.NewExampleService()
	ctrl := controllers.NewExampleController(svc)

	examples := rg.Group("/examples")
	{
		examples.GET("", ctrl.List)
		examples.GET("/:id", ctrl.GetByID)
		examples.POST("", ctrl.Create)
		examples.PATCH("/:id", ctrl.Update)
		examples.DELETE("/:id", ctrl.Delete)
	}
}
