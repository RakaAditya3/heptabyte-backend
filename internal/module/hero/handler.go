package hero

import (
	"net/http"
	"novalux-backend/internal/database"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(s Service) *Handler {
	return &Handler{service: s}
}

// GET /api/hero/active
func (h *Handler) GetActive(c *gin.Context) {
	item, err := h.service.GetActive()
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "no active hero banner"})
		return
	}
	c.JSON(http.StatusOK, item)
}

// GET /api/hero
func (h *Handler) List(c *gin.Context) {
	items, err := h.service.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// GET /api/hero/:id
func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")
	item, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "hero not found"})
		return
	}
	c.JSON(http.StatusOK, item)
}

// POST /api/hero
func (h *Handler) Create(c *gin.Context) {
	var payload database.HeroBanner
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.Create(&payload); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, payload)
}

// PUT /api/hero/:id
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	existing, err := h.service.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "hero not found"})
		return
	}

	var payload database.HeroBanner
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// update fields
	existing.Title = payload.Title
	existing.Subtitle = payload.Subtitle
	existing.ImageURL = payload.ImageURL
	existing.CTA = payload.CTA
	existing.CTALink = payload.CTALink
	existing.IsActive = payload.IsActive

	if err := h.service.Update(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, existing)
}

// DELETE /api/hero/:id
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.service.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"deleted": id})
}
