package auth

import (
	"context"
	"crypto/ecdsa"
	"errors"

	"github.com/SultanAbbas0/chat-app/internal/domain"
	"github.com/SultanAbbas0/chat-app/internal/pkg/validator"
	"github.com/SultanAbbas0/chat-app/internal/utils"
	"github.com/golang-jwt/jwt/v5"
)

type AuthUseCase interface {
	Login(ctx context.Context, email, password string) (string, error)
	Signup(ctx context.Context, email, password, username string) (string, error)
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
func (uc *authUseCase) Signup(ctx context.Context, email, password, username string) (string, error) {
	existingUser, _ := uc.userRepo.GetByEmail(ctx, email)
	if existingUser != nil {
		return "", errors.New("email already in use")
	}
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return "", err
	}
	if err := validator.ValidateEmail(email); err != nil {
		return "", err
	}
	if err := validator.ValidatePassword(password); err != nil {
		return "", err
	}
	if err := validator.ValidateUsername(username); err != nil {
		return "", err
	}

	newUser := &domain.User{
		Email:        email,
		PasswordHash: hashedPassword,
		Username:     username,
	}
	if err := uc.userRepo.Create(ctx, newUser); err != nil {
		return "", err
	}

	return uc.Login(ctx, email, password)
}
