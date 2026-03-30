package database

import (
	"context"

	"github.com/SultanAbbas0/chat-app/internal/domain"
	"gorm.io/gorm"
)

type ProfileRepository struct {
	db *gorm.DB
}

func NewProfileRepository(db *gorm.DB) *ProfileRepository {
	return &ProfileRepository{db: db}
}

func (r *ProfileRepository) Create(ctx context.Context, profile *domain.Profile) error {
	return r.db.Create(profile).Error
}

func (r *ProfileRepository) GetByUserID(ctx context.Context, userID uint) (*domain.Profile, error) {
	var profile domain.Profile
	if err := r.db.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *ProfileRepository) UpdateNickname(ctx context.Context, userID uint, nickname string) error {
	return r.db.Model(&domain.Profile{}).Where("user_id = ?", userID).Update("nickname", nickname).Error
}

func (r *ProfileRepository) UpdateAvatarURL(ctx context.Context, userID uint, avatarURL string) error {
	return r.db.Model(&domain.Profile{}).Where("user_id = ?", userID).Update("avatar_url", avatarURL).Error
}

func (r *ProfileRepository) UpdateBio(ctx context.Context, userID uint, bio string) error {
	return r.db.Model(&domain.Profile{}).Where("user_id = ?", userID).Update("bio", bio).Error
}
