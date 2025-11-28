package pricing

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service Service
}

func NewHandler(s Service) *Handler {
	return &Handler{service: s}
}

// GET /api/pricing
func (h *Handler) List(c *gin.Context) {
	data, _ := h.service.List()
	c.JSON(http.StatusOK, data)
}

// GET /api/pricing/:id
func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")
	pid, _ := uuid.Parse(id)

	data, err := h.service.GetByID(pid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "pricing package not found"})
		return
	}
	c.JSON(http.StatusOK, data)
}

// POST /api/pricing
func (h *Handler) Create(c *gin.Context) {
	var req CreatePricingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := h.service.Create(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, data)
}

// PUT /api/pricing/:id
func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	pid, _ := uuid.Parse(id)

	var req UpdatePricingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := h.service.Update(pid, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "pricing package not found"})
		return
	}

	c.JSON(http.StatusOK, data)
}

// DELETE /api/pricing/:id
func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	pid, _ := uuid.Parse(id)

	err := h.service.Delete(pid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "pricing package not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": id})
}
