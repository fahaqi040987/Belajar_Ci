package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

var (
	ErrOrderNotFound   = errors.New("pesanan tidak ditemukan")
	ErrCartEmpty       = errors.New("keranjang belanja kosong")
	ErrOutOfStock      = errors.New("stok produk tidak mencukupi")
	ErrTotalOverflow   = errors.New("total pesanan melebihi batas yang didukung")
	ErrOrderNotPayable = errors.New("pesanan tidak dalam status menunggu pembayaran")
)

type OrderService struct {
	queries *generated.Queries
	db      *sql.DB
}

func NewOrderService(q *generated.Queries, db *sql.DB) *OrderService {
	return &OrderService{queries: q, db: db}
}

type CreateOrderInput struct {
	CustomerID      int32
	OrderCode       string
	AddressSnapshot string
	ShippingMethod  string
	ShippingCost    int32
	PaymentMethod   string
	Notes           string
}

// CreateFromCart membuat order dari isi keranjang secara atomik:
//   - harga yang dipakai adalah harga efektif (flash sale ikut dihitung),
//   - stok divalidasi ulang di dalam transaksi dan didekrementasi dengan
//     syarat `stok >= qty`, sehingga tidak mungkin terjadi oversell,
//   - kalau stok berubah di tengah jalan, seluruh transaksi di-rollback.
func (s *OrderService) CreateFromCart(ctx context.Context, in CreateOrderInput) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	qtx := s.queries.WithTx(tx)

	cartItems, err := qtx.GetCartItems(ctx, in.CustomerID)
	if err != nil {
		return 0, fmt.Errorf("get cart items: %w", err)
	}
	if len(cartItems) == 0 {
		return 0, ErrCartEmpty
	}

	var subtotal int64
	for _, item := range cartItems {
		if item.Qty < 1 {
			return 0, fmt.Errorf("jumlah untuk %s tidak valid", item.NamaProduk)
		}
		if item.Stok < item.Qty {
			return 0, fmt.Errorf("%w: %s (tersisa %d)", ErrOutOfStock, item.NamaProduk, item.Stok)
		}
		subtotal += item.Harga * int64(item.Qty)
	}

	total := subtotal + int64(in.ShippingCost)
	if total > math.MaxInt32 {
		return 0, ErrTotalOverflow
	}

	result, err := qtx.CreateOrder(ctx, generated.CreateOrderParams{
		OrderCode:       in.OrderCode,
		CustomerID:      in.CustomerID,
		AddressSnapshot: in.AddressSnapshot,
		ShippingMethod:  in.ShippingMethod,
		ShippingCost:    in.ShippingCost,
		PaymentMethod:   in.PaymentMethod,
		Subtotal:        int32(subtotal),
		Discount:        0,
		Total:           int32(total),
		Notes:           sql.NullString{String: in.Notes, Valid: in.Notes != ""},
	})
	if err != nil {
		return 0, fmt.Errorf("create order: %w", err)
	}

	orderID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ambil id order: %w", err)
	}

	for _, item := range cartItems {
		if err := qtx.CreateOrderItem(ctx, generated.CreateOrderItemParams{
			OrderID:    int32(orderID),
			IDProduk:   item.IDProduk,
			NamaProduk: item.NamaProduk,
			Harga:      int32(item.Harga),
			Qty:        item.Qty,
			Subtotal:   int32(item.Harga * int64(item.Qty)),
		}); err != nil {
			return 0, fmt.Errorf("create order item: %w", err)
		}

		res, err := qtx.DecrementProductStock(ctx, generated.DecrementProductStockParams{
			Stok:     item.Qty,
			IDProduk: item.IDProduk,
			Stok_2:   item.Qty,
		})
		if err != nil {
			return 0, fmt.Errorf("update product stock: %w", err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return 0, fmt.Errorf("cek update stok: %w", err)
		}
		if affected == 0 {
			return 0, fmt.Errorf("%w: %s", ErrOutOfStock, item.NamaProduk)
		}

		if err := qtx.IncrementSoldCount(ctx, generated.IncrementSoldCountParams{
			SoldCount: item.Qty,
			IDProduk:  item.IDProduk,
		}); err != nil {
			return 0, fmt.Errorf("increment sold count: %w", err)
		}
	}

	if err := qtx.ClearCart(ctx, in.CustomerID); err != nil {
		return 0, fmt.Errorf("clear cart: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit transaction: %w", err)
	}

	return orderID, nil
}

func (s *OrderService) GetByCode(ctx context.Context, code string) (generated.Order, error) {
	order, err := s.queries.GetOrderByCode(ctx, code)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return generated.Order{}, ErrOrderNotFound
		}
		return generated.Order{}, err
	}
	return order, nil
}

func (s *OrderService) GetByID(ctx context.Context, id int32) (generated.Order, error) {
	order, err := s.queries.GetOrder(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return generated.Order{}, ErrOrderNotFound
		}
		return generated.Order{}, err
	}
	return order, nil
}

func (s *OrderService) ListByCustomer(ctx context.Context, customerID int32, limit, offset int32) ([]generated.ListOrdersByCustomerRow, error) {
	return s.queries.ListOrdersByCustomer(ctx, generated.ListOrdersByCustomerParams{
		CustomerID: customerID,
		Limit:      limit,
		Offset:     offset,
	})
}

func (s *OrderService) GetItems(ctx context.Context, orderID int32) ([]generated.GetOrderItemsRow, error) {
	return s.queries.GetOrderItems(ctx, orderID)
}

// SetPaymentInfo menyimpan token Snap supaya transaksi tidak dibuat berulang kali.
func (s *OrderService) SetPaymentInfo(ctx context.Context, orderID int32, channel, token, redirectURL string) error {
	return s.queries.SetOrderPaymentInfo(ctx, generated.SetOrderPaymentInfoParams{
		PaymentChannel:  sql.NullString{String: channel, Valid: channel != ""},
		SnapToken:       sql.NullString{String: token, Valid: token != ""},
		SnapRedirectUrl: sql.NullString{String: redirectURL, Valid: redirectURL != ""},
		ID:              orderID,
	})
}

// MarkPaid mengubah order menjadi paid secara idempotent (hanya dari pending_payment).
// changed=false berarti notifikasi duplikat / order sudah tidak bisa dibayar.
func (s *OrderService) MarkPaid(ctx context.Context, orderCode string, amount int64, channel string) (bool, error) {
	order, err := s.GetByCode(ctx, orderCode)
	if err != nil {
		return false, err
	}

	res, err := s.queries.MarkOrderPaid(ctx, generated.MarkOrderPaidParams{
		PaidAmount: sql.NullInt32{Int32: int32(min64(amount, math.MaxInt32)), Valid: amount > 0},
		ID:         order.ID,
	})
	if err != nil {
		return false, fmt.Errorf("mark order paid: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("cek update order: %w", err)
	}
	if affected == 0 {
		return false, nil
	}

	if channel != "" {
		_ = s.queries.SetOrderPaymentInfo(ctx, generated.SetOrderPaymentInfoParams{
			PaymentChannel:  sql.NullString{String: channel, Valid: true},
			SnapToken:       order.SnapToken,
			SnapRedirectUrl: order.SnapRedirectUrl,
			ID:              order.ID,
		})
	}
	return true, nil
}

// ReleaseOrder membatalkan/mengexpire order yang masih pending_payment dan
// mengembalikan stok yang sempat direservasi. Idempotent: kalau statusnya sudah
// bukan pending_payment, tidak ada perubahan.
func (s *OrderService) ReleaseOrder(ctx context.Context, orderID int32, expired bool) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	qtx := s.queries.WithTx(tx)

	var res sql.Result
	if expired {
		res, err = qtx.MarkOrderExpired(ctx, orderID)
	} else {
		res, err = qtx.MarkOrderCancelled(ctx, orderID)
	}
	if err != nil {
		return false, fmt.Errorf("update status order: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("cek update status: %w", err)
	}
	if affected == 0 {
		return false, nil
	}

	items, err := qtx.GetOrderItems(ctx, orderID)
	if err != nil {
		return false, fmt.Errorf("ambil item order: %w", err)
	}
	for _, item := range items {
		if err := qtx.IncrementProductStock(ctx, generated.IncrementProductStockParams{
			Stok:     item.Qty,
			IDProduk: item.IDProduk,
		}); err != nil {
			return false, fmt.Errorf("kembalikan stok: %w", err)
		}
		if err := qtx.DecrementSoldCount(ctx, generated.DecrementSoldCountParams{
			SoldCount: item.Qty,
			IDProduk:  item.IDProduk,
		}); err != nil {
			return false, fmt.Errorf("koreksi sold count: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return false, fmt.Errorf("commit transaction: %w", err)
	}
	return true, nil
}

// allowedStatuses membatasi status yang boleh di-set manual dari admin panel
// agar tidak ada nilai di luar ENUM yang masuk ke database.
var allowedStatuses = map[string]bool{
	"pending_payment": true,
	"paid":            true,
	"processing":      true,
	"shipped":         true,
	"delivered":       true,
	"cancelled":       true,
	"refunded":        true,
	"expired":         true,
}

func (s *OrderService) UpdateStatus(ctx context.Context, orderID int32, status string) error {
	if !allowedStatuses[status] {
		return fmt.Errorf("status %q tidak dikenal", status)
	}

	switch status {
	case "paid":
		return s.queries.UpdateOrderPaid(ctx, orderID)
	case "shipped":
		return s.queries.UpdateOrderShipped(ctx, orderID)
	case "delivered":
		return s.queries.UpdateOrderDelivered(ctx, orderID)
	case "cancelled":
		_, err := s.ReleaseOrder(ctx, orderID, false)
		return err
	case "expired":
		_, err := s.ReleaseOrder(ctx, orderID, true)
		return err
	default:
		return s.queries.UpdateOrderStatus(ctx, generated.UpdateOrderStatusParams{
			Status: generated.OrdersStatus(status),
			ID:     orderID,
		})
	}
}

func (s *OrderService) ListAdmin(ctx context.Context, limit, offset int32) ([]generated.ListOrdersAdminRow, error) {
	return s.queries.ListOrdersAdmin(ctx, generated.ListOrdersAdminParams{
		Limit:  limit,
		Offset: offset,
	})
}

func min64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
