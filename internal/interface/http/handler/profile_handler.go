package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/SultanAbbas0/chat-app/internal/usecase"
)

type ProfileHandler struct {
	profileUseCase *usecase.ProfileUseCase
}

func NewProfileHandler(profileUseCase *usecase.ProfileUseCase) *ProfileHandler {
	return &ProfileHandler{profileUseCase: profileUseCase}
}

type ProfileRequest struct {
	UserID    uint   `json:"user_id"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
}

func (h *ProfileHandler) CreateProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req ProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	err := h.profileUseCase.CreateProfile(req.UserID, req.Nickname, req.AvatarURL, req.Bio)
	if err != nil {
		http.Error(w, "Failed to create profile", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *ProfileHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}
	uid, err := strconv.ParseUint(userID, 10, 64)
	if err != nil {
		http.Error(w, "Invalid user_id", http.StatusBadRequest)
		return
	}
	profile, err := h.profileUseCase.GetProfile(uint(uid))
	if err != nil {
		http.Error(w, "Failed to get profile", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(profile)
}
func (h *ProfileHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req ProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	err := h.profileUseCase.UpdateNickname(req.UserID, req.Nickname)
	if err != nil {
		http.Error(w, "Failed to update nickname", http.StatusInternalServerError)
		return
	}
	err = h.profileUseCase.UpdateAvatarURL(req.UserID, req.AvatarURL)
	if err != nil {
		http.Error(w, "Failed to update avatar URL", http.StatusInternalServerError)
		return
	}
	err = h.profileUseCase.UpdateBio(req.UserID, req.Bio)
	if err != nil {
		http.Error(w, "Failed to update bio", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}
