package model

import "time"

type CloudSave struct {
	ID          string
	UserID      string
	SaveData    []byte
	LastSavedAt time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}