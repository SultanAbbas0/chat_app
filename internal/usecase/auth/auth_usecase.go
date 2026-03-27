package auth

import (
	"context"
	"crypto/ecdsa"
	"errors"

	"github.com/SultanAbbas0/chat-app/internal/domain"
	"github.com/SultanAbbas0/chat-app/internal/utils"
	"github.com/golang-jwt/jwt/v5"
)

type AuthUseCase interface {
	Login(ctx context.Context, email, password string) (string, error)
}

type authUseCase struct {
	userRepo   domain.UserRepository
	privateKey *ecdsa.PrivateKey
}

func NewAuthUseCase(userRepo domain.UserRepository, key *ecdsa.PrivateKey) AuthUseCase {
	return &authUseCase{userRepo: userRepo, privateKey: key}
}

func (uc *authUseCase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if !utils.CheckPassword(password, user.PasswordHash) {
		return "", errors.New("invalid credentials")
	}

	t := jwt.New(jwt.SigningMethodES256)
	s, err := t.SignedString(uc.privateKey)
	if err != nil {
		return "", err
	}
	return s, nil

}
