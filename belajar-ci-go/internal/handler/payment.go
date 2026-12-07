package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/payment"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type PaymentHandler struct {
	orderSvc *service.OrderService
	custSvc  *service.CustomerAuthService
	snap     *payment.Snap
	store    sessions.Store
	baseURL  string
}

func NewPaymentHandler(
	orderSvc *service.OrderService,
	custSvc *service.CustomerAuthService,
	snap *payment.Snap,
	store sessions.Store,
	baseURL string,
) *PaymentHandler {
	return &PaymentHandler{orderSvc: orderSvc, custSvc: custSvc, snap: snap, store: store, baseURL: baseURL}
}

func (h *PaymentHandler) ShowPayment(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	customerName, _ := c.Get("customer_nama").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	orderCode := c.Param("order_code")

	order, err := h.orderSvc.GetByCode(c.Request().Context(), orderCode)
	if err != nil {
		if errors.Is(err, service.ErrOrderNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "Pesanan tidak ditemukan")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memuat pesanan")
	}

	// Pastikan order ini milik customer yang sedang login.
	if order.CustomerID != customerID {
		return echo.NewHTTPError(http.StatusForbidden, "Akses ditolak")
	}

	view := public.PaymentView{
		ScriptURL:  h.snap.ScriptURL(),
		ClientKey:  h.snap.ClientKey,
		Production: h.snap.IsProduction(),
	}

	switch order.Status {
	case generated.OrdersStatusPendingPayment:
		if !h.snap.Enabled() {
			view.Notice = "Payment gateway belum dikonfigurasi. Hubungi admin untuk menyelesaikan pembayaran."
			break
		}

		token := order.SnapToken.String
		redirectURL := order.SnapRedirectUrl.String

		if !order.SnapToken.Valid || token == "" {
			token, redirectURL, err = h.createSnapTransaction(c.Request().Context(), order, customerID)
			if err != nil {
				log.Printf("payment: gagal membuat transaksi snap untuk %s: %v", order.OrderCode, err)
				view.Notice = "Gagal membuat transaksi pembayaran. Silakan coba lagi beberapa saat."
				break
			}
			if err := h.orderSvc.SetPaymentInfo(c.Request().Context(), order.ID, "", token, redirectURL); err != nil {
				log.Printf("payment: gagal menyimpan token snap untuk %s: %v", order.OrderCode, err)
			}
		}

		view.Enabled = true
		view.SnapToken = token
		view.RedirectURL = redirectURL

	case generated.OrdersStatusPaid, generated.OrdersStatusProcessing,
		generated.OrdersStatusShipped, generated.OrdersStatusDelivered:
		view.Notice = "Pembayaran untuk pesanan ini sudah diterima."

	case generated.OrdersStatusCancelled:
		view.Notice = "Pesanan ini sudah dibatalkan."

	case generated.OrdersStatusExpired:
		view.Notice = "Pesanan ini sudah kedaluwarsa. Silakan buat pesanan baru."

	default:
		view.Notice = "Status pesanan tidak dapat dibayar."
	}

	return render(c, http.StatusOK, public.PaymentPage(order, customerName, 0, csrfToken, view))
}

// createSnapTransaction membuat transaksi Snap untuk sebuah order.
func (h *PaymentHandler) createSnapTransaction(ctx context.Context, order generated.Order, customerID int32) (string, string, error) {
	items, err := h.orderSvc.GetItems(ctx, order.ID)
	if err != nil {
		return "", "", err
	}

	itemDetails := make([]payment.ItemDetail, 0, len(items)+1)
	var sum int64
	for _, it := range items {
		name := it.NamaProduk
		if len([]rune(name)) > 50 {
			name = string([]rune(name)[:50])
		}
		itemDetails = append(itemDetails, payment.ItemDetail{
			ID:       strconv.Itoa(int(it.ID)),
			Name:     name,
			Price:    int64(it.Harga),
			Quantity: int64(it.Qty),
		})
		sum += int64(it.Harga) * int64(it.Qty)
	}

	// Midtrans mewajibkan total item_details == gross_amount.
	if diff := int64(order.Total) - sum; diff > 0 {
		itemDetails = append(itemDetails, payment.ItemDetail{
			ID:       "shipping",
			Name:     "Ongkos Kirim",
			Price:    diff,
			Quantity: 1,
		})
	} else if diff != 0 {
		// Ada diskon / penyesuaian yang tidak bisa direpresentasikan sebagai item
		// negatif, jadi kirim satu baris ringkasan saja.
		itemDetails = []payment.ItemDetail{{
			ID:       order.OrderCode,
			Name:     "Pesanan " + order.OrderCode,
			Price:    int64(order.Total),
			Quantity: 1,
		}}
	}

	var customer *payment.CustomerDetail
	if profile, err := h.custSvc.GetProfile(ctx, customerID); err == nil {
		customer = &payment.CustomerDetail{
			FirstName: profile.NamaLengkap,
			Email:     profile.Email,
			Phone:     profile.Phone,
		}
	}

	resp, err := h.snap.CreateTransaction(ctx, payment.ChargeRequest{
		OrderID:     order.OrderCode,
		GrossAmount: int64(order.Total),
		Items:       itemDetails,
		Customer:    customer,
		FinishURL:   h.baseURL + "/dashboard/orders/" + order.OrderCode,
		ExpiryHours: 24,
	})
	if err != nil {
		return "", "", err
	}

	return resp.Token, resp.RedirectURL, nil
}

// Notification menerima webhook HTTP notification dari Midtrans.
// Endpoint ini TIDAK memakai CSRF (dipanggil server-ke-server) dan wajib
// memverifikasi signature_key sebelum mengubah status order.
func (h *PaymentHandler) Notification(c echo.Context) error {
	if !h.snap.Enabled() {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "payment gateway disabled"})
	}

	var notif payment.Notification
	if err := json.NewDecoder(http.MaxBytesReader(c.Response(), c.Request().Body, 1<<20)).Decode(&notif); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"status": "invalid payload"})
	}

	if !h.snap.VerifyNotification(&notif) {
		log.Printf("payment: signature tidak valid untuk order %q (status %s)", notif.OrderID, notif.TransactionStatus)
		return c.JSON(http.StatusUnauthorized, map[string]string{"status": "invalid signature"})
	}

	ctx := c.Request().Context()

	order, err := h.orderSvc.GetByCode(ctx, strings.TrimSpace(notif.OrderID))
	if err != nil {
		log.Printf("payment: notifikasi untuk order tidak dikenal %q", notif.OrderID)
		return c.JSON(http.StatusNotFound, map[string]string{"status": "order not found"})
	}

	switch notif.Outcome() {
	case payment.OutcomePaid:
		changed, err := h.orderSvc.MarkPaid(ctx, order.OrderCode, notif.GrossAmountInt(), notif.PaymentType)
		if err != nil {
			log.Printf("payment: gagal menandai order %s paid: %v", order.OrderCode, err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"status": "failed to update order"})
		}
		if changed {
			log.Printf("payment: order %s lunas via %s", order.OrderCode, notif.PaymentType)
		}

	case payment.OutcomeExpired:
		if _, err := h.orderSvc.ReleaseOrder(ctx, order.ID, true); err != nil {
			log.Printf("payment: gagal expire order %s: %v", order.OrderCode, err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"status": "failed to expire order"})
		}

	case payment.OutcomeCancelled:
		if _, err := h.orderSvc.ReleaseOrder(ctx, order.ID, false); err != nil {
			log.Printf("payment: gagal membatalkan order %s: %v", order.OrderCode, err)
			return c.JSON(http.StatusInternalServerError, map[string]string{"status": "failed to cancel order"})
		}
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
