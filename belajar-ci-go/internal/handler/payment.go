package handler

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type PaymentHandler struct {
	orderSvc *service.OrderService
	store    sessions.Store
}

func NewPaymentHandler(orderSvc *service.OrderService, store sessions.Store) *PaymentHandler {
	return &PaymentHandler{orderSvc: orderSvc, store: store}
}

func (h *PaymentHandler) ShowPayment(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	customerName, _ := c.Get("customer_nama").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	orderCode := c.Param("order_code")

	order, err := h.orderSvc.GetByCode(c.Request().Context(), orderCode)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Pesanan tidak ditemukan")
	}

	// Verify customer owns this order
	if order.CustomerID != customerID {
		return echo.NewHTTPError(http.StatusForbidden, "Akses ditolak")
	}

	return render(c, http.StatusOK, public.PaymentPage(order, customerName, 0, csrfToken))
}

func (h *PaymentHandler) ConfirmPayment(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)

	orderCode := c.Param("order_code")

	order, err := h.orderSvc.GetByCode(c.Request().Context(), orderCode)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Pesanan tidak ditemukan")
	}

	if order.CustomerID != customerID {
		return echo.NewHTTPError(http.StatusForbidden, "Akses ditolak")
	}

	if err := h.orderSvc.SimulatePayment(c.Request().Context(), order.ID); err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Gagal konfirmasi pembayaran: "+err.Error())
		return c.Redirect(http.StatusFound, "/payment/"+orderCode)
	}

	middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Pembayaran berhasil dikonfirmasi")
	return c.Redirect(http.StatusFound, "/dashboard/orders/"+orderCode)
}
