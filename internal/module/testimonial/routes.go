package testimonial

import (
	"novalux-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	repo := NewRepository()
	svc := NewService(repo)
	h := NewHandler(svc)

	r := rg.Group("/testimonials")
	{
		r.GET("/", h.List)
		r.GET("/featured", h.ListFeatured)
		r.GET("/:id", h.GetByID)

		r.POST("/", middleware.AuthRequired(), h.Create)
		r.PUT("/:id", middleware.AuthRequired(), h.Update)
		r.DELETE("/:id", middleware.AuthRequired(), h.Delete)
	}

}
