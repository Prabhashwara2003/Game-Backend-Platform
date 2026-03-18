package dto

type ProfileResponse struct {
	UserID      string  `json:"user_id"`
	DisplayName string  `json:"display_name"`
	Level       int     `json:"level"`
	XP          int     `json:"xp"`
	AvatarURL   *string `json:"avatar_url,omitempty"`
}

type UpdateProfileRequest struct {
	DisplayName string  `json:"display_name" binding:"required,min=3,max=30"`
	AvatarURL   *string `json:"avatar_url,omitempty"`
}

type UpdateProfileResponse struct {
	UserID      string  `json:"user_id"`
	DisplayName string  `json:"display_name"`
	Level       int     `json:"level"`
	XP          int     `json:"xp"`
	AvatarURL   *string `json:"avatar_url,omitempty"`
	Message     string  `json:"message"`
}