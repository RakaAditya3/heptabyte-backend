package upload

import (
	"net/http"

	"novalux-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Upload(c *gin.Context) {
	folder := c.Param("folder") // projects/blog/team/client-logos/etc.

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file missing"})
		return
	}

	// Optional: validate file type
	ctype := header.Header.Get("Content-Type")
	if ctype != "image/jpeg" && ctype != "image/png" && ctype != "image/webp" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid image type"})
		return
	}

	url, err := utils.UploadToSupabase(folder, file, header)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"url": url,
	})
}
