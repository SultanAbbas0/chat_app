package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/SultanAbbas0/chat-app/internal/usecase"
)

type FriendshipHandler struct {
	friendshipUseCase *usecase.FriendshipUseCase
}

func NewFriendshipHandler(uc *usecase.FriendshipUseCase) *FriendshipHandler {
	return &FriendshipHandler{friendshipUseCase: uc}
}

func (h *FriendshipHandler) AddFriend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	claims, ok := usecase.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	var req struct {
		FriendID uint `json:"friend_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	err := h.friendshipUseCase.AddFriend(claims.UserID, req.FriendID)
	if err != nil {
		fmt.Printf("Error adding friend: %v\n", err) // Log the error for debugging
		http.Error(w, "Failed to add friend", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
