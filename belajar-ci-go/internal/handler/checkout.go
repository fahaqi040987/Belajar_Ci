package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type CheckoutHandler struct {
	cartSvc    *service.CartService
	addressSvc *service.AddressService
	orderSvc   *service.OrderService
	store      sessions.Store
}

func NewCheckoutHandler(cartSvc *service.CartService, addressSvc *service.AddressService, orderSvc *service.OrderService, store sessions.Store) *CheckoutHandler {
	return &CheckoutHandler{cartSvc: cartSvc, addressSvc: addressSvc, orderSvc: orderSvc, store: store}
}

func (h *CheckoutHandler) ShowCheckout(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	customerName, _ := c.Get("customer_nama").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	items, err := h.cartSvc.GetCart(c.Request().Context(), customerID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	if len(items) == 0 {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Keranjang belanja kosong")
		return c.Redirect(http.StatusFound, "/cart")
	}

	addresses, _ := h.addressSvc.List(c.Request().Context(), customerID)

	var subtotal int32
	for _, item := range items {
		subtotal += item.Harga * item.Qty
	}

	return render(c, http.StatusOK, public.CheckoutPage(items, addresses, subtotal, customerName, int64(len(items)), csrfToken))
}

func (h *CheckoutHandler) ProcessCheckout(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)

	addressID, _ := strconv.Atoi(c.FormValue("address_id"))
	shippingMethod := c.FormValue("shipping_method")
	paymentMethod := c.FormValue("payment_method")
	notes := c.FormValue("notes")

	// Build address snapshot
	address, err := h.addressSvc.Get(c.Request().Context(), int32(addressID), customerID)
	if err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Alamat tidak ditemukan")
		return c.Redirect(http.StatusFound, "/checkout")
	}

	addrSnapshot, _ := json.Marshal(map[string]interface{}{
		"label":          address.Label,
		"penerima":       address.Penerima,
		"phone":          address.Phone,
		"provinsi":       address.Provinsi,
		"kota":           address.Kota,
		"kecamatan":      address.Kecamatan,
		"kode_pos":       address.KodePos,
		"alamat_lengkap": address.AlamatLengkap,
	})

	orderCode := fmt.Sprintf("ORD-%d-%d", time.Now().Unix(), customerID)

	// Shipping cost placeholder (could be calculated based on method)
	var shippingCost int32
	switch shippingMethod {
	case "reguler":
		shippingCost = 15000
	case "express":
		shippingCost = 25000
	default:
		shippingCost = 10000
	}

	_, err = h.orderSvc.CreateFromCart(c.Request().Context(), customerID, orderCode, string(addrSnapshot), shippingMethod, shippingCost, paymentMethod, notes)
	if err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Gagal membuat pesanan: "+err.Error())
		return c.Redirect(http.StatusFound, "/checkout")
	}

	return c.Redirect(http.StatusFound, "/payment/"+orderCode)
}
