package handlers

import (
	"net/http"
	"user-service/services"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	ser *services.Service
}

func NewHandler(ser *services.Service) *Handler {
	return &Handler{
		ser: ser,
	}
}

func (h *Handler) GetHealthHandler(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{
		"message": "live",
	})

}
