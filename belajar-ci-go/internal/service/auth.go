package service

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

type AuthService struct {
	queries *generated.Queries
}

func NewAuthService(q *generated.Queries) *AuthService {
	return &AuthService{queries: q}
}

type UserSession struct {
	ID       int32
	Username string
	Level    string
}

func (s *AuthService) Login(ctx context.Context, username, password string) (*UserSession, error) {
	user, err := s.queries.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("invalid username or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, fmt.Errorf("invalid username or password")
	}

	level, err := s.queries.GetLevel(ctx, user.IDLevel)
	if err != nil {
		return nil, fmt.Errorf("get user level: %w", err)
	}

	return &UserSession{
		ID:       user.ID,
		Username: user.Username,
		Level:    level.NamaLevel,
	}, nil
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}
