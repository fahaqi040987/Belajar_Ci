package service

import (
	"context"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

type CartService struct {
	queries *generated.Queries
}

func NewCartService(q *generated.Queries) *CartService {
	return &CartService{queries: q}
}

func (s *CartService) AddItem(ctx context.Context, customerID, productID int32, qty int32) error {
	return s.queries.AddToCart(ctx, generated.AddToCartParams{
		CustomerID: customerID,
		IDProduk:   productID,
		Qty:        qty,
	})
}

func (s *CartService) GetCart(ctx context.Context, customerID int32) ([]generated.GetCartItemsRow, error) {
	return s.queries.GetCartItems(ctx, customerID)
}

func (s *CartService) UpdateQty(ctx context.Context, cartItemID, customerID, qty int32) error {
	return s.queries.UpdateCartQty(ctx, generated.UpdateCartQtyParams{
		Qty:        qty,
		ID:         cartItemID,
		CustomerID: customerID,
	})
}

func (s *CartService) RemoveItem(ctx context.Context, cartItemID, customerID int32) error {
	return s.queries.RemoveCartItem(ctx, generated.RemoveCartItemParams{
		ID:         cartItemID,
		CustomerID: customerID,
	})
}

func (s *CartService) Clear(ctx context.Context, customerID int32) error {
	return s.queries.ClearCart(ctx, customerID)
}

func (s *CartService) CartCount(ctx context.Context, customerID int32) (int64, error) {
	result, err := s.queries.CountCartItems(ctx, customerID)
	if err != nil {
		return 0, err
	}
	// CountCartItems returns interface{} due to COALESCE; handle type assertion
	switch v := result.(type) {
	case int64:
		return v, nil
	case []uint8:
		var n int64
		for _, b := range v {
			n = n*10 + int64(b-'0')
		}
		return n, nil
	default:
		return 0, nil
	}
}
