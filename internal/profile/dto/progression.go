package dto

type AddXPRequest struct {
	Amount int `json:"amount" binding:"required,min=1"`
}

type AddXPResponse struct {
	UserID      string  `json:"user_id"`
	DisplayName string  `json:"display_name"`
	Level       int     `json:"level"`
	XP          int     `json:"xp"`
	AvatarURL   *string `json:"avatar_url,omitempty"`
	Message     string  `json:"message"`
}