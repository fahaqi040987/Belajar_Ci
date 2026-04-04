package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type PublicContactHandler struct{}

func NewPublicContactHandler() *PublicContactHandler {
	return &PublicContactHandler{}
}

func (h *PublicContactHandler) Index(c echo.Context) error {
	customerName, _ := c.Get("customer_nama").(string)
	var cartCount int64
	if cc, ok := c.Get("cart_count").(int64); ok {
		cartCount = cc
	}
	return render(c, http.StatusOK, public.ContactPage(customerName, cartCount))
}
