package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
)

type OrderService struct {
	queries *generated.Queries
	db      *sql.DB
}

func NewOrderService(q *generated.Queries, db *sql.DB) *OrderService {
	return &OrderService{queries: q, db: db}
}

func (s *OrderService) CreateFromCart(ctx context.Context, customerID int32, orderCode, addressSnapshot, shippingMethod string, shippingCost int32, paymentMethod string, notes string) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	qtx := s.queries.WithTx(tx)

	cartItems, err := qtx.GetCartItems(ctx, customerID)
	if err != nil {
		return 0, fmt.Errorf("get cart items: %w", err)
	}
	if len(cartItems) == 0 {
		return 0, fmt.Errorf("cart is empty")
	}

	var subtotal int32
	for _, item := range cartItems {
		subtotal += item.Harga * item.Qty
	}

	total := subtotal + shippingCost

	result, err := qtx.CreateOrder(ctx, generated.CreateOrderParams{
		OrderCode:       orderCode,
		CustomerID:      customerID,
		AddressSnapshot: addressSnapshot,
		ShippingMethod:  shippingMethod,
		ShippingCost:    shippingCost,
		PaymentMethod:   paymentMethod,
		Subtotal:        subtotal,
		Discount:        0,
		Total:           total,
		Notes:           sql.NullString{String: notes, Valid: notes != ""},
	})
	if err != nil {
		return 0, fmt.Errorf("create order: %w", err)
	}

	orderID, _ := result.LastInsertId()

	for _, item := range cartItems {
		itemSubtotal := item.Harga * item.Qty
		if err := qtx.CreateOrderItem(ctx, generated.CreateOrderItemParams{
			OrderID:    int32(orderID),
			IDProduk:   item.IDProduk,
			NamaProduk: item.NamaProduk,
			Harga:      item.Harga,
			Qty:        item.Qty,
			Subtotal:   itemSubtotal,
		}); err != nil {
			return 0, fmt.Errorf("create order item: %w", err)
		}

		if err := qtx.UpdateProductStock(ctx, generated.UpdateProductStockParams{
			Stok:     item.Qty,
			IDProduk: item.IDProduk,
			Stok_2:   item.Qty,
		}); err != nil {
			return 0, fmt.Errorf("update product stock: %w", err)
		}

		if err := qtx.IncrementSoldCount(ctx, generated.IncrementSoldCountParams{
			SoldCount: item.Qty,
			IDProduk:  item.IDProduk,
		}); err != nil {
			return 0, fmt.Errorf("increment sold count: %w", err)
		}
	}

	if err := qtx.ClearCart(ctx, customerID); err != nil {
		return 0, fmt.Errorf("clear cart: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit transaction: %w", err)
	}

	return orderID, nil
}

func (s *OrderService) GetByCode(ctx context.Context, code string) (generated.Order, error) {
	return s.queries.GetOrderByCode(ctx, code)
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

func (s *OrderService) UpdateStatus(ctx context.Context, orderID int32, status string) error {
	switch status {
	case "paid":
		return s.queries.UpdateOrderPaid(ctx, orderID)
	case "shipped":
		return s.queries.UpdateOrderShipped(ctx, orderID)
	case "delivered":
		return s.queries.UpdateOrderDelivered(ctx, orderID)
	default:
		return s.queries.UpdateOrderStatus(ctx, generated.UpdateOrderStatusParams{
			Status: generated.OrdersStatus(status),
			ID:     orderID,
		})
	}
}

func (s *OrderService) SimulatePayment(ctx context.Context, orderID int32) error {
	return s.queries.UpdateOrderPaid(ctx, orderID)
}

func (s *OrderService) ListAdmin(ctx context.Context, limit, offset int32) ([]generated.ListOrdersAdminRow, error) {
	return s.queries.ListOrdersAdmin(ctx, generated.ListOrdersAdminParams{
		Limit:  limit,
		Offset: offset,
	})
}
