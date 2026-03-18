package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"game-backend-platform/internal/save/dto"
	"game-backend-platform/internal/save/service"
)

type SaveHandler struct {
	saveService *service.SaveService
}

func NewSaveHandler(saveService *service.SaveService) *SaveHandler {
	return &SaveHandler{saveService: saveService}
}

// GetSave godoc
// @Summary Get cloud save
// @Description Return the logged-in player's cloud save data
// @Tags save
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.GetSaveResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /save [get]
func (h *SaveHandler) GetSave(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user context missing"})
		return
	}

	userID, ok := userIDValue.(string)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user context"})
		return
	}

	res, err := h.saveService.GetSave(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch cloud save"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// UpdateSave godoc
// @Summary Update cloud save
// @Description Replace the logged-in player's cloud save data
// @Tags save
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateSaveRequest true "Update save request"
// @Success 200 {object} dto.UpdateSaveResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /save [put]
func (h *SaveHandler) UpdateSave(c *gin.Context) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user context missing"})
		return
	}

	userID, ok := userIDValue.(string)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user context"})
		return
	}

	var req dto.UpdateSaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	res, err := h.saveService.UpdateSave(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update cloud save"})
		return
	}

	c.JSON(http.StatusOK, res)
}