package dto

type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

type ProfileResponse struct {
	ID        uint         `json:"id"`
	Nickname  string       `json:"nickname"`
	AvatarURL string       `json:"avatarURL"`
	User      UserResponse `json:"user"`
}

type SearchProfilesResponse struct {
	Profiles   []ProfileResponse `json:"profiles"`
	NextCursor string            `json:"nextCursor,omitempty"`
}

type ProfileRequest struct {
	UserID    uint   `json:"user_id"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
}
