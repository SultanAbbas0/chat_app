package dto

type ConversationResponse struct {
	ID uint `json:"id"`
}

type ChangeConversationTitleRequest struct {
	Title          string `json:"title"`
	ConversationID uint   `json:"conversation_id"`
}
