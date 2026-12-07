package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

const (
	// MaxQtyPerItem membatasi jumlah per baris keranjang agar tidak ada input absurd.
	MaxQtyPerItem int32 = 99
)

var (
	ErrCartQtyInvalid = errors.New("jumlah tidak valid")
	ErrProductEmpty   = errors.New("stok produk habis")
)

type CartService struct {
	queries *generated.Queries
}

func NewCartService(q *generated.Queries) *CartService {
	return &CartService{queries: q}
}

// AddItem menambahkan produk ke keranjang dengan validasi stok terhadap qty yang
// sudah ada di keranjang (bukan hanya qty yang baru dikirim form).
func (s *CartService) AddItem(ctx context.Context, customerID, productID, qty int32) error {
	if qty < 1 {
		return fmt.Errorf("%w: jumlah minimal 1", ErrCartQtyInvalid)
	}

	product, err := s.queries.GetProduct(ctx, productID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("produk tidak ditemukan")
		}
		return fmt.Errorf("ambil produk: %w", err)
	}
	if product.Stok <= 0 {
		return fmt.Errorf("%w: %s", ErrProductEmpty, product.NamaProduk)
	}

	existing := int32(0)
	current, err := s.queries.GetCartQtyForProduct(ctx, generated.GetCartQtyForProductParams{
		CustomerID: customerID,
		IDProduk:   productID,
	})
	switch {
	case err == nil:
		existing = current
	case errors.Is(err, sql.ErrNoRows):
		existing = 0
	default:
		return fmt.Errorf("cek keranjang: %w", err)
	}

	total := existing + qty
	if total > product.Stok {
		return fmt.Errorf("stok %s tidak mencukupi: tersisa %d, di keranjang sudah %d", product.NamaProduk, product.Stok, existing)
	}
	if total > MaxQtyPerItem {
		return fmt.Errorf("%w: maksimal %d item per produk", ErrCartQtyInvalid, MaxQtyPerItem)
	}

	return s.queries.AddToCart(ctx, generated.AddToCartParams{
		CustomerID: customerID,
		IDProduk:   productID,
		Qty:        qty,
	})
}

func (s *CartService) GetCart(ctx context.Context, customerID int32) ([]generated.GetCartItemsRow, error) {
	return s.queries.GetCartItems(ctx, customerID)
}

// UpdateQty memvalidasi kepemilikan item dan batas stok sebelum mengubah jumlah.
func (s *CartService) UpdateQty(ctx context.Context, cartItemID, customerID, qty int32) error {
	if qty < 1 {
		return fmt.Errorf("%w: jumlah minimal 1 (hapus item untuk membatalkan)", ErrCartQtyInvalid)
	}
	if qty > MaxQtyPerItem {
		return fmt.Errorf("%w: maksimal %d item per produk", ErrCartQtyInvalid, MaxQtyPerItem)
	}

	item, err := s.queries.GetCartItem(ctx, generated.GetCartItemParams{
		ID:         cartItemID,
		CustomerID: customerID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("item keranjang tidak ditemukan")
		}
		return fmt.Errorf("ambil item keranjang: %w", err)
	}
	if qty > item.Stok {
		return fmt.Errorf("%w: stok tersisa %d", ErrProductEmpty, item.Stok)
	}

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
	// CountCartItems memakai COALESCE sehingga nilainya bisa datang sebagai
	// interface{} (int64 atau []byte tergantung driver).
	switch v := result.(type) {
	case int64:
		return v, nil
	case int32:
		return int64(v), nil
	case []uint8:
		var n int64
		for _, b := range v {
			if b < '0' || b > '9' {
				continue
			}
			n = n*10 + int64(b-'0')
		}
		return n, nil
	default:
		return 0, nil
	}
}
