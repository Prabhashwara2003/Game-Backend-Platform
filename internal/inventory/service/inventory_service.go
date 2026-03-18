package service

import (
	"context"

	"game-backend-platform/internal/inventory/dto"
	"game-backend-platform/internal/inventory/repository"
)

type InventoryService struct {
	repo *repository.InventoryRepository
}

func NewInventoryService(repo *repository.InventoryRepository) *InventoryService {
	return &InventoryService{repo: repo}
}

func (s *InventoryService) GetInventory(ctx context.Context, userID string) (*dto.GetInventoryResponse, error) {
	items, err := s.repo.FindAllByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	responseItems := make([]dto.InventoryItemResponse, 0, len(items))
	for _, item := range items {
		responseItems = append(responseItems, dto.InventoryItemResponse{
			ID:       item.ID,
			ItemID:   item.ItemID,
			ItemName: item.ItemName,
			ItemType: item.ItemType,
			Quantity: item.Quantity,
		})
	}

	return &dto.GetInventoryResponse{
		UserID: userID,
		Items:  responseItems,
	}, nil
}

func (s *InventoryService) AddItem(ctx context.Context, userID string, req dto.AddItemRequest) (*dto.ItemActionResponse, error) {
	item, err := s.repo.UpsertItem(ctx, userID, req.ItemID, req.ItemName, req.ItemType, req.Quantity)
	if err != nil {
		return nil, err
	}

	return &dto.ItemActionResponse{
		Message:  "item added successfully",
		ItemID:   item.ItemID,
		Quantity: item.Quantity,
	}, nil
}

func (s *InventoryService) UpdateItemQuantity(ctx context.Context, userID, itemID string, req dto.UpdateItemQuantityRequest) (*dto.ItemActionResponse, error) {
	item, err := s.repo.UpdateQuantity(ctx, userID, itemID, req.Quantity)
	if err != nil {
		return nil, err
	}

	return &dto.ItemActionResponse{
		Message:  "item quantity updated successfully",
		ItemID:   item.ItemID,
		Quantity: item.Quantity,
	}, nil
}

func (s *InventoryService) DeleteItem(ctx context.Context, userID, itemID string) (*dto.ItemActionResponse, error) {
	if err := s.repo.DeleteItem(ctx, userID, itemID); err != nil {
		return nil, err
	}

	return &dto.ItemActionResponse{
		Message:  "item deleted successfully",
		ItemID:   itemID,
		Quantity: 0,
	}, nil
}