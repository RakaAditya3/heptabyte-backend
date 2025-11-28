package team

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

func (h *Handler) List(c *gin.Context) {
	data, _ := h.service.List()
	c.JSON(http.StatusOK, data)
}

func (h *Handler) GetByID(c *gin.Context) {
	id := c.Param("id")
	uid, _ := uuid.Parse(id)

	member, err := h.service.GetByID(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "team member not found"})
		return
	}

	c.JSON(http.StatusOK, member)
}

func (h *Handler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")
	member, err := h.service.GetBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "team member not found"})
		return
	}

	c.JSON(http.StatusOK, member)
}

func (h *Handler) Create(c *gin.Context) {
	var req CreateTeamMemberRequest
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

	var req UpdateTeamMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	data, err := h.service.Update(uid, req)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "team member not found"})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	uid, _ := uuid.Parse(id)

	err := h.service.Delete(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "team member not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"deleted": id})
}
