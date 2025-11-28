package newsletter

import (
	"novalux-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	repo := NewRepository()
	svc := NewService(repo)
	h := NewHandler(svc)

	r := rg.Group("/newsletter")
	{
		r.POST("/", h.Create)

		r.GET("/", middleware.AuthRequired(), h.List)
		r.GET("/:id", middleware.AuthRequired(), h.GetByID)
		r.DELETE("/:id", middleware.AuthRequired(), h.Delete)
	}

}
