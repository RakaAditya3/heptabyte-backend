package auth

import (
	"novalux-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	repo := NewRepository()
	svc := NewService(repo)
	h := NewHandler(svc)

	r := rg.Group("/auth")
	{
		r.POST("/login", h.Login)
		r.POST("/register", h.RegisterAdmin)
		r.GET("/me", middleware.AuthRequired(), h.GetProfile)
	}
}
