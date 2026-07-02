package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/SultanAbbas0/chat-app/internal/interface/http/dto"
	"github.com/SultanAbbas0/chat-app/internal/usecase"
)

type ConversationsHandler struct {
	usecase.ConversationsUseCase
}

func NewConversationsHandler(uc usecase.ConversationsUseCase) *ConversationsHandler {
	return &ConversationsHandler{ConversationsUseCase: uc}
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

	resp := dto.ConversationResponse{ID: convo.ID}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *ConversationsHandler) ChangeConversationTitle(w http.ResponseWriter, r *http.Request) {
	_, ok := usecase.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	req := dto.ChangeConversationTitleRequest{}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := h.ConversationsUseCase.ChangeConversationTitle(req.ConversationID, req.Title)

	if err != nil {
		http.Error(w, "Failed to change conversation title", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
