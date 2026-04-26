package usecase

import "context"

type Claims struct {
	UserID uint
	Role   string // optional
}

type TokenService interface {
	Verify(tokenString string) (Claims, error)
}

// Put/get claims in context
type ctxKey int

const claimsKey ctxKey = iota

func WithClaims(ctx context.Context, c Claims) context.Context {
	return context.WithValue(ctx, claimsKey, c)
}

func ClaimsFromContext(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(claimsKey).(Claims)
	return c, ok
}
