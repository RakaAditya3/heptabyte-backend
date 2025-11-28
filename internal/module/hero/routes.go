package hero

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	repo := NewRepository()
	svc := NewService(repo)
	h := NewHandler(svc)

	group := rg.Group("/hero")
	{
		group.GET("/active", h.GetActive) // get current active hero
		group.GET("/", h.List)            // list all banners
		group.GET("/:id", h.GetByID)      // get by id
		group.POST("/", h.Create)         // create
		group.PUT("/:id", h.Update)       // update
		group.DELETE("/:id", h.Delete)    // delete
	}
}
