package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"football-api/internal/usecase"
)

type StadiumHandler struct {
	usecase usecase.StadiumUseCase
}

func NewStadiumHandler(usecase usecase.StadiumUseCase) *StadiumHandler {
	return &StadiumHandler{usecase: usecase}
}

func (h *StadiumHandler) CreateStadium(c *gin.Context) {
	var stadium usecase.StadiumRequest
	if err := c.ShouldBindJSON(&stadium); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	err := h.usecase.CreateStadium(stadium)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Stadium created successfully"})
}

func (h *StadiumHandler) GetStadium(c *gin.Context) {
	id := c.Param("id")
	stadium, err := h.usecase.GetStadium(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Stadium not found"})
		return
	}
	c.JSON(http.StatusOK, stadium)
}

func (h *StadiumHandler) UpdateStadium(c *gin.Context) {
	id := c.Param("id")
	var stadium usecase.StadiumRequest
	if err := c.ShouldBindJSON(&stadium); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	err := h.usecase.UpdateStadium(id, stadium)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Stadium updated successfully"})
}

func (h *StadiumHandler) DeleteStadium(c *gin.Context) {
	id := c.Param("id")
	err := h.usecase.DeleteStadium(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

func (h *StadiumHandler) ListStadiums(c *gin.Context) {
	stadiums, err := h.usecase.ListStadiums()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stadiums)
}