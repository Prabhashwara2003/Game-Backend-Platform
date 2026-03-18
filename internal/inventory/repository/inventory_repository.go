package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	inventoryModel "game-backend-platform/internal/inventory/model"
)

type InventoryRepository struct {
	db *pgxpool.Pool
}

func NewInventoryRepository(db *pgxpool.Pool) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) FindAllByUserID(ctx context.Context, userID string) ([]inventoryModel.InventoryItem, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, item_id, item_name, item_type, quantity, created_at, updated_at
		FROM inventory_items
		WHERE user_id = $1
		ORDER BY created_at ASC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []inventoryModel.InventoryItem
	for rows.Next() {
		var item inventoryModel.InventoryItem
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.ItemID,
			&item.ItemName,
			&item.ItemType,
			&item.Quantity,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

func (r *InventoryRepository) UpsertItem(ctx context.Context, userID, itemID, itemName, itemType string, quantity int) (*inventoryModel.InventoryItem, error) {
	var item inventoryModel.InventoryItem

	err := r.db.QueryRow(ctx, `
		INSERT INTO inventory_items (user_id, item_id, item_name, item_type, quantity)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, item_id)
		DO UPDATE SET
			quantity = inventory_items.quantity + EXCLUDED.quantity,
			item_name = EXCLUDED.item_name,
			item_type = EXCLUDED.item_type,
			updated_at = NOW()
		RETURNING id, user_id, item_id, item_name, item_type, quantity, created_at, updated_at
	`, userID, itemID, itemName, itemType, quantity).Scan(
		&item.ID,
		&item.UserID,
		&item.ItemID,
		&item.ItemName,
		&item.ItemType,
		&item.Quantity,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *InventoryRepository) UpdateQuantity(ctx context.Context, userID, itemID string, quantity int) (*inventoryModel.InventoryItem, error) {
	var item inventoryModel.InventoryItem

	err := r.db.QueryRow(ctx, `
		UPDATE inventory_items
		SET quantity = $3,
		    updated_at = NOW()
		WHERE user_id = $1 AND item_id = $2
		RETURNING id, user_id, item_id, item_name, item_type, quantity, created_at, updated_at
	`, userID, itemID, quantity).Scan(
		&item.ID,
		&item.UserID,
		&item.ItemID,
		&item.ItemName,
		&item.ItemType,
		&item.Quantity,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &item, nil
}

func (r *InventoryRepository) DeleteItem(ctx context.Context, userID, itemID string) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM inventory_items
		WHERE user_id = $1 AND item_id = $2
	`, userID, itemID)
	return err
}