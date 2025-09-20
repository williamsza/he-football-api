package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"football-api/internal/usecase"
)

type MatchHandler struct {
	matchUseCase usecase.MatchUseCase
}

func NewMatchHandler(matchUseCase usecase.MatchUseCase) *MatchHandler {
	return &MatchHandler{matchUseCase: matchUseCase}
}

func (h *MatchHandler) CreateMatch(c *gin.Context) {
	var match usecase.MatchRequest
	if err := c.ShouldBindJSON(&match); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.matchUseCase.CreateMatch(match)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Match created successfully"})
}

func (h *MatchHandler) GetMatch(c *gin.Context) {
	id := c.Param("id")
	match, err := h.matchUseCase.GetMatch(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, match)
}

func (h *MatchHandler) UpdateMatch(c *gin.Context) {
	id := c.Param("id")
	var match usecase.MatchRequest
	if err := c.ShouldBindJSON(&match); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.matchUseCase.UpdateMatch(id, match)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Match updated successfully"})
}

func (h *MatchHandler) DeleteMatch(c *gin.Context) {
	id := c.Param("id")
	err := h.matchUseCase.DeleteMatch(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Match deleted successfully"})
}

func (h *MatchHandler) ListMatches(c *gin.Context) {
	matches, err := h.matchUseCase.ListMatches()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, matches)
}