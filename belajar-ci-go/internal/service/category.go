package service

import (
	"context"
	"fmt"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

type CategoryService struct {
	queries *generated.Queries
}

func NewCategoryService(q *generated.Queries) *CategoryService {
	return &CategoryService{queries: q}
}

func (s *CategoryService) List(ctx context.Context) ([]generated.ListCategoriesRow, error) {
	return s.queries.ListCategories(ctx)
}

func (s *CategoryService) Get(ctx context.Context, id int32) (generated.GetCategoryRow, error) {
	return s.queries.GetCategory(ctx, id)
}

func (s *CategoryService) Create(ctx context.Context, name string) (int64, error) {
	result, err := s.queries.CreateCategory(ctx, name)
	if err != nil {
		return 0, fmt.Errorf("create category: %w", err)
	}
	id, _ := result.LastInsertId()
	return id, nil
}

func (s *CategoryService) Update(ctx context.Context, id int32, name string) error {
	return s.queries.UpdateCategory(ctx, generated.UpdateCategoryParams{
		NamaKategori: name,
		IDKategori:   id,
	})
}

func (s *CategoryService) Delete(ctx context.Context, id int32) error {
	return s.queries.DeleteCategory(ctx, id)
}
