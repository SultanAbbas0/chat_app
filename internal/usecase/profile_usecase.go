package usecase

import (
	"context"
	"errors"

	"github.com/SultanAbbas0/chat-app/internal/domain"
)

type ProfileUseCase struct {
	profileRepo domain.ProfileRepository
}

func NewProfileUseCase(profileRepo domain.ProfileRepository) *ProfileUseCase {
	return &ProfileUseCase{profileRepo: profileRepo}
}

func (uc *ProfileUseCase) CreateProfile(userID uint, nickname, avatarURL, bio string) error {
	profile := &domain.Profile{
		UserID:    userID,
		Nickname:  nickname,
		AvatarURL: avatarURL,
		Bio:       bio,
	}
	return uc.profileRepo.Create(context.Background(), profile)
}

func (uc *ProfileUseCase) GetProfile(userID uint) (*domain.Profile, error) {
	return uc.profileRepo.GetByUserID(context.Background(), userID)
}

func (uc *ProfileUseCase) UpdateNickname(userID uint, nickname string) error {
	if nickname == "" {
		return errors.New("nickname cannot be empty")
	}

	if len(nickname) > 50 {
		return errors.New("nickname cannot exceed 50 characters")
	}

	return uc.profileRepo.UpdateNickname(context.Background(), userID, nickname)
}

func (uc *ProfileUseCase) UpdateAvatarURL(userID uint, avatarURL string) error {

	return uc.profileRepo.UpdateAvatarURL(context.Background(), userID, avatarURL)
}

func (uc *ProfileUseCase) UpdateBio(userID uint, bio string) error {
	if len(bio) > 160 {
		return errors.New("bio cannot exceed 160 characters")
	}

	return uc.profileRepo.UpdateBio(context.Background(), userID, bio)
}

func (uc *ProfileUseCase) GetProfilesBySearch(q string, limit int, cursorID *int64, currentUserID uint) ([]*domain.Profile, error) {
	return uc.profileRepo.GetProfilesBySearch(q, limit, cursorID, currentUserID)
}
