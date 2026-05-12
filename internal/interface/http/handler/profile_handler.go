package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/SultanAbbas0/chat-app/internal/usecase"
	"github.com/SultanAbbas0/chat-app/internal/utils"
)

type ProfileHandler struct {
	profileUseCase *usecase.ProfileUseCase
}

type userPublicDTO struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

type profilePublicDTO struct {
	ID        uint          `json:"id"`
	Nickname  string        `json:"nickname"`
	AvatarURL string        `json:"avatarURL"`
	User      userPublicDTO `json:"user"`
}

type searchProfilesResponse struct {
	Profiles   []profilePublicDTO `json:"profiles"`
	NextCursor string             `json:"nextCursor,omitempty"`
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

	claims, ok := usecase.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	profile, err := h.profileUseCase.GetProfile(claims.UserID)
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

	claims, ok := usecase.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req ProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	userID := claims.UserID

	err := h.profileUseCase.UpdateNickname(userID, req.Nickname)
	if err != nil {
		http.Error(w, "Failed to update nickname", http.StatusInternalServerError)
		return
	}
	err = h.profileUseCase.UpdateAvatarURL(userID, req.AvatarURL)
	if err != nil {
		http.Error(w, "Failed to update avatar URL", http.StatusInternalServerError)
		return
	}
	err = h.profileUseCase.UpdateBio(userID, req.Bio)
	if err != nil {
		http.Error(w, "Failed to update bio", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *ProfileHandler) GetProfilesBySearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	claims, ok := usecase.ClaimsFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		http.Error(w, "missing q", http.StatusBadRequest)
		return
	}

	// limit := parseLimit(r, 10, 50)
	limit := 10
	max := 50
	if s := r.URL.Query().Get("limit"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 && v <= max {
			limit = v
		}
	}

	cursorStr := r.URL.Query().Get("cursor")
	var cursorID *int64
	if cursorStr != "" {
		id, err := utils.DecodeInt64Cursor(cursorStr)
		if err != nil {
			http.Error(w, "invalid cursor", http.StatusBadRequest)
			return
		}
		cursorID = &id
	}

	profiles, err := h.profileUseCase.GetProfilesBySearch(q, limit, cursorID, claims.UserID)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}

	resp := searchProfilesResponse{}

	// determine next cursor
	if len(profiles) > limit {
		profiles = profiles[:limit]
		resp.NextCursor = utils.EncodeInt64Cursor(int64(profiles[len(profiles)-1].ID))
	}

	//TODO: REFACTOR: put this in usecase and return DTOs directly
	resp.Profiles = make([]profilePublicDTO, 0, len(profiles))
	for _, p := range profiles {
		dto := profilePublicDTO{
			ID:        p.ID,
			Nickname:  p.Nickname,
			AvatarURL: p.AvatarURL,
			User: userPublicDTO{
				ID:       p.User.ID,
				Username: p.User.Username,
			},
		}
		resp.Profiles = append(resp.Profiles, dto)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
