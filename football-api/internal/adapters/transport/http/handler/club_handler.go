package handler

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"football-api/internal/usecase"
)

type ClubHandler struct {
	clubUseCase usecase.ClubUseCase
}

func NewClubHandler(clubUseCase usecase.ClubUseCase) *ClubHandler {
	return &ClubHandler{clubUseCase: clubUseCase}
}

func (h *ClubHandler) CreateClub(c *gin.Context) {
	var club usecase.ClubRequest
	if err := c.ShouldBindJSON(&club); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdClub, err := h.clubUseCase.CreateClub(club)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdClub)
}

func (h *ClubHandler) GetClub(c *gin.Context) {
	id := c.Param("id")
	club, err := h.clubUseCase.GetClub(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, club)
}

func (h *ClubHandler) UpdateClub(c *gin.Context) {
	id := c.Param("id")
	var club usecase.ClubRequest
	if err := c.ShouldBindJSON(&club); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedClub, err := h.clubUseCase.UpdateClub(id, club)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedClub)
}

func (h *ClubHandler) DeleteClub(c *gin.Context) {
	id := c.Param("id")
	if err := h.clubUseCase.DeleteClub(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *ClubHandler) ListClubs(c *gin.Context) {
	clubs, err := h.clubUseCase.ListClubs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, clubs)
}