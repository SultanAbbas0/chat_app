package handler

import (
	"encoding/json"
	"fmt"

	"net/http"
	"strconv"

	"github.com/SultanAbbas0/chat-app/internal/domain"
	"github.com/SultanAbbas0/chat-app/internal/interface/http/dto"
	"github.com/SultanAbbas0/chat-app/internal/usecase"
)

type MessageHandler struct {
	messageUseCase usecase.MessageUseCase
	chatService    *usecase.ChatService
}

func NewMessageHandler(messageUseCase usecase.MessageUseCase, chatService *usecase.ChatService) *MessageHandler {
	return &MessageHandler{
		messageUseCase: messageUseCase,
		chatService:    chatService,
	}
}

func (h *MessageHandler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	req := dto.MessageRequest{}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	claims, ok := usecase.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	message := &domain.Message{
		ConversationID: req.ConversationID,
		Content:        req.Content,
		SenderID:       claims.UserID,
	}

	createdMessage, err := h.messageUseCase.CreateMessage(message)
	if err != nil {
		http.Error(w, "Failed to create message", http.StatusInternalServerError)
		return
	}

	h.chatService.Publish(*createdMessage)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(createdMessage)
}

func (h *MessageHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, ok := usecase.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	conversationIDStr := r.URL.Query().Get("conversation_id")
	if conversationIDStr == "" {
		http.Error(w, "conversation_id is required", http.StatusBadRequest)
		return
	}
	var conversationID uint
	_, err := fmt.Sscanf(conversationIDStr, "%d", &conversationID)
	if err != nil {
		http.Error(w, "Invalid conversation_id", http.StatusBadRequest)
		return
	}

	limit := 10
	max := 30
	if s := r.URL.Query().Get("limit"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 && v <= max {
			limit = v
		}
	}

	cursorIDStr := r.URL.Query().Get("cursor_id")
	var cursorID *uint
	if cursorIDStr != "" {
		var id uint
		_, err := fmt.Sscanf(cursorIDStr, "%d", &id)
		if err != nil {
			http.Error(w, "Invalid cursor_id", http.StatusBadRequest)
			return
		}
		cursorID = &id
	}

	messages, err := h.messageUseCase.GetMessagesByConversationID(conversationID, limit, cursorID)
	if err != nil {
		http.Error(w, "Failed to get messages", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(messages)
}
