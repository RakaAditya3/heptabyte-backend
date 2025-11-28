package upload

import (
	"novalux-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	h := NewHandler()

	r := rg.Group("/upload")
	{
		// FORMAT:
		// POST /api/upload/:folder
		r.POST("/:folder", middleware.AuthRequired(), h.Upload)
	}
}
