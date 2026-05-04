package database

import (
	"context"
	"fmt"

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

// TODO: make it not display the current user.
func (r *ProfileRepository) GetProfilesBySearch(q string, limit int, cursorID *int64, currentUserID uint) ([]*domain.Profile, error) {
	like := fmt.Sprintf("%%%s%%", q)
	fetch := limit + 1

	tx := r.db.
		Model(&domain.Profile{}).
		Joins("JOIN users ON users.id = profiles.user_id").
		Where("(profiles.nickname ILIKE ? OR users.username ILIKE ?)", like, like).
		Where("profiles.user_id <> ?", currentUserID).
		Preload("User").
		Order("profiles.id ASC").
		Limit(fetch)

	if cursorID != nil {
		tx = tx.Where("id > ?", *cursorID)
	}

	var profiles []*domain.Profile
	if err := tx.Find(&profiles).Error; err != nil {
		return nil, err
	}

	return profiles, nil

}
