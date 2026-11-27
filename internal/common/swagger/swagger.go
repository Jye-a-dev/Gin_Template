package swagger

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/swag"
)

// Register mounts Swagger UI at swaggerPath (default /docs) and OpenAPI JSON at /docs-json.
func Register(r *gin.Engine, swaggerPath string) {
	basePath := "/" + strings.Trim(swaggerPath, "/")
	if basePath == "/" {
		basePath = "/docs"
	}

	r.GET(basePath, func(c *gin.Context) {
		c.Redirect(http.StatusFound, basePath+"/index.html")
	})

	r.GET(basePath+"/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.GET("/docs-json", func(c *gin.Context) {
		doc, err := swag.ReadDoc()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "Failed to read OpenAPI specification",
			})
			return
		}
		c.Data(http.StatusOK, "application/json; charset=utf-8", []byte(doc))
	})
}
