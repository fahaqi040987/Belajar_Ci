package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

type ReviewService struct {
	queries *generated.Queries
}

func NewReviewService(q *generated.Queries) *ReviewService {
	return &ReviewService{queries: q}
}

func (s *ReviewService) Create(ctx context.Context, productID, customerID, orderID int32, rating int32, komentar string) error {
	if err := s.queries.CreateReview(ctx, generated.CreateReviewParams{
		IDProduk:   productID,
		CustomerID: customerID,
		OrderID:    orderID,
		Rating:     int8(rating),
		Komentar:   sql.NullString{String: komentar, Valid: komentar != ""},
	}); err != nil {
		return fmt.Errorf("create review: %w", err)
	}

	avgRow, err := s.queries.GetAverageRating(ctx, productID)
	if err != nil {
		return fmt.Errorf("get average rating: %w", err)
	}

	var avgStr string
	switch v := avgRow.AvgRating.(type) {
	case []uint8:
		avgStr = string(v)
	case string:
		avgStr = v
	default:
		avgStr = "0"
	}

	if err := s.queries.UpdateProductRating(ctx, generated.UpdateProductRatingParams{
		RatingAvg:   avgStr,
		RatingCount: int32(avgRow.Total),
		IDProduk:    productID,
	}); err != nil {
		return fmt.Errorf("update product rating: %w", err)
	}

	return nil
}

func (s *ReviewService) ListByProduct(ctx context.Context, productID int32, limit, offset int32) ([]generated.ListReviewsByProductRow, error) {
	return s.queries.ListReviewsByProduct(ctx, generated.ListReviewsByProductParams{
		IDProduk: productID,
		Limit:    limit,
		Offset:   offset,
	})
}

func (s *ReviewService) HasReviewed(ctx context.Context, customerID, productID, orderID int32) (bool, error) {
	count, err := s.queries.HasReviewed(ctx, generated.HasReviewedParams{
		CustomerID: customerID,
		IDProduk:   productID,
		OrderID:    orderID,
	})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
