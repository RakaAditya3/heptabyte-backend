package team_portfolio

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

// GET /api/team-portfolio/member/:member_id
func (h *Handler) ListByMember(c *gin.Context) {
	memberID := c.Param("member_id")
	uid, _ := uuid.Parse(memberID)

	data, err := h.service.ListByMember(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "portfolio not found"})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")
	uid, _ := uuid.Parse(id)

	pf, err := h.service.GetByID(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "portfolio not found"})
		return
	}

	c.JSON(http.StatusOK, pf)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreatePortfolioRequest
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

func (h *Handler) Update(c *gin.Context) {
	id := c.Param("id")
	uid, _ := uuid.Parse(id)

	var req UpdatePortfolioRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := h.service.Update(uid, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "portfolio not found"})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	uid, _ := uuid.Parse(id)

	err := h.service.Delete(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "portfolio not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": id})
}
