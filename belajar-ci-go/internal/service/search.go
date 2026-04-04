package service

import (
	"context"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

type SearchService struct {
	queries *generated.Queries
}

func NewSearchService(q *generated.Queries) *SearchService {
	return &SearchService{queries: q}
}

type SearchParams struct {
	SearchTerm string
	CategoryID int32
	MinPrice   int32
	MaxPrice   int32
	Page       int32
	PerPage    int32
}

func (s *SearchService) Search(ctx context.Context, params SearchParams) ([]generated.SearchProductsRow, int64, error) {
	offset := (params.Page - 1) * params.PerPage

	results, err := s.queries.SearchProducts(ctx, generated.SearchProductsParams{
		SearchTerm:   params.SearchTerm,
		SearchTerm_2: params.SearchTerm,
		CategoryID:   params.CategoryID,
		MinPrice:     params.MinPrice,
		MaxPrice:     params.MaxPrice,
		Limit:        params.PerPage,
		Offset:       offset,
	})
	if err != nil {
		return nil, 0, err
	}

	total, err := s.queries.CountSearchProducts(ctx, generated.CountSearchProductsParams{
		SearchTerm:   params.SearchTerm,
		SearchTerm_2: params.SearchTerm,
		CategoryID:   params.CategoryID,
		MinPrice:     params.MinPrice,
		MaxPrice:     params.MaxPrice,
	})
	if err != nil {
		return nil, 0, err
	}

	return results, total, nil
}

func (s *SearchService) Autocomplete(ctx context.Context, term string) ([]generated.SearchAutocompleteRow, error) {
	return s.queries.SearchAutocomplete(ctx, term)
}
