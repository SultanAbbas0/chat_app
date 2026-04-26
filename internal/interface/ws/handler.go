package ws

import (
	"net/http"

	"github.com/SultanAbbas0/chat-app/internal/usecase"
	"github.com/gorilla/websocket"
)

type Handler struct {
	chatService *usecase.ChatService
}

func NewHandler(chatService *usecase.ChatService) *Handler {
	return &Handler{chatService: chatService}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// TODO: tighten this in production to only allow specific origins
		return true
	},
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	room := r.URL.Query().Get("room")
	if room == "" {
		http.Error(w, "room parameter is required", http.StatusBadRequest)
		return
	}
	userId := r.URL.Query().Get("userId")
	if userId == "" {
		http.Error(w, "userId parameter is required", http.StatusBadRequest)
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "Failed to upgrade to WebSocket", http.StatusInternalServerError)
		return
	}
	client := NewClient(conn, room, userId, h.chatService)
	client.Run()

}
