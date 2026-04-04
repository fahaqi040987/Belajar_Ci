package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type PublicProductHandler struct {
	svc *service.ProductService
}

func NewPublicProductHandler(svc *service.ProductService) *PublicProductHandler {
	return &PublicProductHandler{svc: svc}
}

func (h *PublicProductHandler) Index(c echo.Context) error {
	products, err := h.svc.List(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	customerName, _ := c.Get("customer_nama").(string)
	var cartCount int64
	if cc, ok := c.Get("cart_count").(int64); ok {
		cartCount = cc
	}

	return render(c, http.StatusOK, public.ProductPage(products, customerName, cartCount))
}
