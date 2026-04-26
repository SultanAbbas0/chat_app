package jwt

import (
	"crypto/ecdsa"
	"errors"
	"fmt"
	"strconv"

	"github.com/SultanAbbas0/chat-app/internal/usecase"
	"github.com/golang-jwt/jwt/v5"
)

type Service struct {
	publicKey *ecdsa.PublicKey
}

func New(publicKey *ecdsa.PublicKey) *Service {
	return &Service{publicKey: publicKey}
}

func (s *Service) Verify(tokenString string) (usecase.Claims, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		// ES256 uses ECDSA signing methods, not HMAC
		if _, ok := t.Method.(*jwt.SigningMethodECDSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.publicKey, nil
	})
	if err != nil {
		return usecase.Claims{}, err
	}

	if !token.Valid {
		return usecase.Claims{}, errors.New("invalid token")
	}

	claimsMap, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return usecase.Claims{}, errors.New("invalid claims")
	}

	sub, ok := claimsMap["sub"].(string)
	if !ok || sub == "" {
		return usecase.Claims{}, errors.New("missing sub claim")
	}

	uid64, err := strconv.ParseUint(sub, 10, 64)
	if err != nil {
		return usecase.Claims{}, errors.New("invalid sub claim")
	}

	role, _ := claimsMap["role"].(string)

	return usecase.Claims{
		UserID: uint(uid64),
		Role:   role,
	}, nil
}
