package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"game-backend-platform/internal/inventory/dto"
	"game-backend-platform/internal/inventory/service"
)

type InventoryHandler struct {
	service *service.InventoryService
}

func NewInventoryHandler(service *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{service: service}
}

func getUserID(c *gin.Context) (string, bool) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user context missing"})
		return "", false
	}

	userID, ok := userIDValue.(string)
	if !ok || userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user context"})
		return "", false
	}

	return userID, true
}

// GetInventory godoc
// @Summary Get inventory
// @Description Return all inventory items for the logged-in player
// @Tags inventory
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.GetInventoryResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /inventory [get]
func (h *InventoryHandler) GetInventory(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	res, err := h.service.GetInventory(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch inventory"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// AddItem godoc
// @Summary Add inventory item
// @Description Add a new item or increase quantity if it already exists
// @Tags inventory
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.AddItemRequest true "Add item request"
// @Success 200 {object} dto.ItemActionResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /inventory/items [post]
func (h *InventoryHandler) AddItem(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	var req dto.AddItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	res, err := h.service.AddItem(c.Request.Context(), userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add item"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// UpdateItemQuantity godoc
// @Summary Update item quantity
// @Description Update inventory item quantity for the logged-in player
// @Tags inventory
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param item_id path string true "Item ID"
// @Param request body dto.UpdateItemQuantityRequest true "Update item quantity request"
// @Success 200 {object} dto.ItemActionResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /inventory/items/{item_id} [put]
func (h *InventoryHandler) UpdateItemQuantity(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	itemID := c.Param("item_id")
	if itemID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "item_id is required"})
		return
	}

	var req dto.UpdateItemQuantityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	res, err := h.service.UpdateItemQuantity(c.Request.Context(), userID, itemID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update item quantity"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// DeleteItem godoc
// @Summary Delete inventory item
// @Description Delete an inventory item for the logged-in player
// @Tags inventory
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param item_id path string true "Item ID"
// @Success 200 {object} dto.ItemActionResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /inventory/items/{item_id} [delete]
func (h *InventoryHandler) DeleteItem(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		return
	}

	itemID := c.Param("item_id")
	if itemID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "item_id is required"})
		return
	}

	res, err := h.service.DeleteItem(c.Request.Context(), userID, itemID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete item"})
		return
	}

	c.JSON(http.StatusOK, res)
}