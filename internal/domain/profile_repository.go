package domain

import "context"

type ProfileRepository interface {
	Create(ctx context.Context, profile *Profile) error
	GetByUserID(ctx context.Context, userID uint) (*Profile, error)
	UpdateNickname(ctx context.Context, userID uint, nickname string) error
	UpdateAvatarURL(ctx context.Context, userID uint, avatarURL string) error
	UpdateBio(ctx context.Context, userID uint, bio string) error
	GetProfilesBySearch(q string, limit int, cursorID *int64, currentUserID uint) ([]*Profile, error)
}
