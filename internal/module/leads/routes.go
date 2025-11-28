package leads

import (
	"novalux-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	repo := NewRepository()
	svc := NewService(repo)
	h := NewHandler(svc)

	r := rg.Group("/leads")
	{
		r.POST("/", h.Create) // public

		r.GET("/", middleware.AuthRequired(), h.List)
		r.GET("/:id", middleware.AuthRequired(), h.GetByID)
		r.PUT("/:id", middleware.AuthRequired(), h.Update)
		r.DELETE("/:id", middleware.AuthRequired(), h.Delete)
	}

}
