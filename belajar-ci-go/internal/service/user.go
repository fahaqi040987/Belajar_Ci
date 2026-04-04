package service

import (
	"context"
	"fmt"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

type UserService struct {
	queries *generated.Queries
}

func NewUserService(q *generated.Queries) *UserService {
	return &UserService{queries: q}
}

func (s *UserService) List(ctx context.Context) ([]generated.ListUsersRow, error) {
	return s.queries.ListUsers(ctx)
}

func (s *UserService) Get(ctx context.Context, id int32) (generated.User, error) {
	return s.queries.GetUser(ctx, id)
}

func (s *UserService) Create(ctx context.Context, levelID int32, username, password string) (int64, error) {
	hash, err := HashPassword(password)
	if err != nil {
		return 0, err
	}

	result, err := s.queries.CreateUser(ctx, generated.CreateUserParams{
		IDLevel:  levelID,
		Username: username,
		Password: hash,
	})
	if err != nil {
		return 0, fmt.Errorf("create user: %w", err)
	}

	id, _ := result.LastInsertId()
	return id, nil
}

func (s *UserService) Update(ctx context.Context, id int32, levelID int32, username string) error {
	return s.queries.UpdateUser(ctx, generated.UpdateUserParams{
		IDLevel:  levelID,
		Username: username,
		ID:       id,
	})
}

func (s *UserService) UpdatePassword(ctx context.Context, id int32, password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	return s.queries.UpdateUserPassword(ctx, generated.UpdateUserPasswordParams{
		Password: hash,
		ID:       id,
	})
}

func (s *UserService) Delete(ctx context.Context, id int32) error {
	return s.queries.DeleteUser(ctx, id)
}

func (s *UserService) Levels(ctx context.Context) ([]generated.Level, error) {
	return s.queries.ListLevels(ctx)
}
