package handler

import (
	"net/http"
	"strconv"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/components"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type CartHandler struct {
	cartSvc *service.CartService
	store   sessions.Store
}

func NewCartHandler(cartSvc *service.CartService, store sessions.Store) *CartHandler {
	return &CartHandler{cartSvc: cartSvc, store: store}
}

func (h *CartHandler) ShowCart(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	customerName, _ := c.Get("customer_nama").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	items, err := h.cartSvc.GetCart(c.Request().Context(), customerID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	flash := middleware.GetCustomerFlash(h.store, c.Request(), c.Response())

	var cartCount int64
	if len(items) > 0 {
		cartCount = int64(len(items))
	}

	return render(c, http.StatusOK, public.CartPage(items, customerName, cartCount, csrfToken, flash))
}

func (h *CartHandler) AddItem(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)

	productID, _ := strconv.Atoi(c.FormValue("id_produk"))
	qty, _ := strconv.Atoi(c.FormValue("qty"))
	if qty < 1 {
		qty = 1
	}

	if err := h.cartSvc.AddItem(c.Request().Context(), customerID, int32(productID), int32(qty)); err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Gagal menambahkan ke keranjang: "+err.Error())
	} else {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Produk berhasil ditambahkan ke keranjang")
	}

	// Check if HTMX request
	if c.Request().Header.Get("HX-Request") == "true" {
		count, _ := h.cartSvc.CartCount(c.Request().Context(), customerID)
		return render(c, http.StatusOK, components.CartBadge(count))
	}

	return c.Redirect(http.StatusFound, "/cart")
}

func (h *CartHandler) UpdateQty(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)

	itemID, _ := strconv.Atoi(c.FormValue("item_id"))
	qty, _ := strconv.Atoi(c.FormValue("qty"))

	if err := h.cartSvc.UpdateQty(c.Request().Context(), int32(itemID), customerID, int32(qty)); err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Gagal update jumlah: "+err.Error())
	}

	return c.Redirect(http.StatusFound, "/cart")
}

func (h *CartHandler) RemoveItem(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)

	itemID, _ := strconv.Atoi(c.Param("id"))

	if err := h.cartSvc.RemoveItem(c.Request().Context(), int32(itemID), customerID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.NoContent(http.StatusOK)
}

func (h *CartHandler) CartCount(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)

	count, _ := h.cartSvc.CartCount(c.Request().Context(), customerID)

	return render(c, http.StatusOK, components.CartBadge(count))
}
