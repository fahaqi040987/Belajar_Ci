package handler

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/token"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

const (
	shippingReguler int32 = 15000
	shippingExpress int32 = 25000

	checkoutTokenKey = "checkout_token"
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
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal memuat keranjang")
	}

	if len(items) == 0 {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Keranjang belanja kosong")
		return c.Redirect(http.StatusFound, "/cart")
	}

	addresses, _ := h.addressSvc.List(c.Request().Context(), customerID)

	var subtotal int64
	for _, item := range items {
		subtotal += item.Harga * int64(item.Qty)
	}

	// Token idempotensi: mencegah double-submit membuat dua order sekaligus.
	checkoutToken := token.Hex(16)
	sess, _ := h.store.Get(c.Request(), middleware.CustomerSessionName)
	sess.Values[checkoutTokenKey] = checkoutToken
	if err := sess.Save(c.Request(), c.Response()); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal menyiapkan sesi checkout")
	}

	return render(c, http.StatusOK, public.CheckoutPage(items, addresses, subtotal, customerName, int64(len(items)), csrfToken, checkoutToken))
}

func (h *CheckoutHandler) ProcessCheckout(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	ctx := c.Request().Context()

	// 1) Validasi token idempotensi.
	sess, _ := h.store.Get(c.Request(), middleware.CustomerSessionName)
	expectedToken, _ := sess.Values[checkoutTokenKey].(string)
	formToken := c.FormValue("checkout_token")
	if expectedToken == "" || subtle.ConstantTimeCompare([]byte(expectedToken), []byte(formToken)) != 1 {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Sesi checkout sudah dipakai atau kedaluwarsa. Silakan ulangi dari keranjang.")
		return c.Redirect(http.StatusFound, "/checkout")
	}
	delete(sess.Values, checkoutTokenKey)
	_ = sess.Save(c.Request(), c.Response())

	// 2) Validasi input.
	addressID, err := strconv.Atoi(c.FormValue("address_id"))
	if err != nil || addressID < 1 {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Pilih alamat pengiriman terlebih dahulu")
		return c.Redirect(http.StatusFound, "/checkout")
	}

	shippingMethod := c.FormValue("shipping_method")
	shippingCost, ok := shippingCostFor(shippingMethod)
	if !ok {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Metode pengiriman tidak dikenal")
		return c.Redirect(http.StatusFound, "/checkout")
	}

	paymentMethod := c.FormValue("payment_method")
	if paymentMethod == "" {
		paymentMethod = "snap"
	}
	notes := c.FormValue("notes")

	address, err := h.addressSvc.Get(ctx, int32(addressID), customerID)
	if err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Alamat tidak ditemukan")
		return c.Redirect(http.StatusFound, "/checkout")
	}

	addrSnapshot, err := json.Marshal(map[string]string{
		"label":          address.Label,
		"penerima":       address.Penerima,
		"phone":          address.Phone,
		"provinsi":       address.Provinsi,
		"kota":           address.Kota,
		"kecamatan":      address.Kecamatan,
		"kode_pos":       address.KodePos,
		"alamat_lengkap": address.AlamatLengkap,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Gagal menyiapkan data alamat")
	}

	orderCode := newOrderCode()

	_, err = h.orderSvc.CreateFromCart(ctx, service.CreateOrderInput{
		CustomerID:      customerID,
		OrderCode:       orderCode,
		AddressSnapshot: string(addrSnapshot),
		ShippingMethod:  shippingMethod,
		ShippingCost:    shippingCost,
		PaymentMethod:   paymentMethod,
		Notes:           notes,
	})
	if err != nil {
		msg := "Gagal membuat pesanan"
		switch {
		case errors.Is(err, service.ErrOutOfStock):
			msg = "Stok produk berubah. Periksa kembali keranjang Anda."
		case errors.Is(err, service.ErrCartEmpty):
			msg = "Keranjang belanja kosong"
		}
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), msg)
		return c.Redirect(http.StatusFound, "/checkout")
	}

	return c.Redirect(http.StatusFound, "/payment/"+orderCode)
}

// newOrderCode membuat kode order yang unik dan tidak mudah ditebak,
// contoh: ORD-20260403-7F3K9QBD
func newOrderCode() string {
	return fmt.Sprintf("ORD-%s-%s", time.Now().Format("20060102"), token.Alnum(8))
}

func shippingCostFor(method string) (int32, bool) {
	switch method {
	case "reguler":
		return shippingReguler, true
	case "express":
		return shippingExpress, true
	default:
		return 0, false
	}
}
