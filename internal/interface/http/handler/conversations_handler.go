package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/SultanAbbas0/chat-app/internal/usecase"
)

type ConversationsHandler struct {
	usecase.ConversationsUseCase
}

func NewConversationsHandler(uc usecase.ConversationsUseCase) *ConversationsHandler {
	return &ConversationsHandler{ConversationsUseCase: uc}
}

type ConversationResponse struct {
	ID uint `json:"id"`
}

func (h *ConversationsHandler) GetPrivateConversationID(w http.ResponseWriter, r *http.Request) {
	claims, ok := usecase.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	otherUserIDStr := r.URL.Query().Get("user_id")
	if otherUserIDStr == "" {
		http.Error(w, "user_id parameter is required", http.StatusBadRequest)
		return
	}
	otherUserID, err := strconv.Atoi(otherUserIDStr)
	if err != nil {
		http.Error(w, "Invalid user_id parameter", http.StatusBadRequest)
		return
	}
	convo, err := h.ConversationsUseCase.GetPrivateConversationID(claims.UserID, uint(otherUserID))
	if err != nil {
		http.Error(w, "Conversation not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	resp := ConversationResponse{ID: convo.ID}
	json.NewEncoder(w).Encode(resp)
}
