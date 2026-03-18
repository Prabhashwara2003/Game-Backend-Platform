package dto

type InventoryItemResponse struct {
	ID       string `json:"id"`
	ItemID   string `json:"item_id"`
	ItemName string `json:"item_name"`
	ItemType string `json:"item_type"`
	Quantity int    `json:"quantity"`
}

type GetInventoryResponse struct {
	UserID string                  `json:"user_id"`
	Items  []InventoryItemResponse `json:"items"`
}

type AddItemRequest struct {
	ItemID   string `json:"item_id" binding:"required"`
	ItemName string `json:"item_name" binding:"required"`
	ItemType string `json:"item_type" binding:"required"`
	Quantity int    `json:"quantity" binding:"required,min=1"`
}

type UpdateItemQuantityRequest struct {
	Quantity int `json:"quantity" binding:"required,min=0"`
}

type ItemActionResponse struct {
	Message  string `json:"message"`
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
}