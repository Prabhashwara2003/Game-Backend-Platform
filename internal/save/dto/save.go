package dto

type GetSaveResponse struct {
	UserID      string      `json:"user_id"`
	SaveData    interface{} `json:"save_data"`
	LastSavedAt string      `json:"last_saved_at"`
}

type UpdateSaveRequest struct {
	SaveData map[string]interface{} `json:"save_data" binding:"required"`
}

type UpdateSaveResponse struct {
	UserID      string      `json:"user_id"`
	SaveData    interface{} `json:"save_data"`
	LastSavedAt string      `json:"last_saved_at"`
	Message     string      `json:"message"`
}