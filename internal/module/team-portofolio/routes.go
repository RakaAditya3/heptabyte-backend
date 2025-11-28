package team_portfolio

import (
	"novalux-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	repo := NewRepository()
	svc := NewService(repo)
	h := NewHandler(svc)

	r := rg.Group("/team-portfolio")
	{
		r.GET("/member/:member_id", h.ListByMember)
		r.GET("/:id", h.GetByID)

		r.POST("/", middleware.AuthRequired(), h.Create)
		r.PUT("/:id", middleware.AuthRequired(), h.Update)
		r.DELETE("/:id", middleware.AuthRequired(), h.Delete)
	}

}
