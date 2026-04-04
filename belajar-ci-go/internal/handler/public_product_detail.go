package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type PublicProductDetailHandler struct {
	productSvc *service.ProductService
	reviewSvc  *service.ReviewService
	queries    *generated.Queries
}

func NewPublicProductDetailHandler(productSvc *service.ProductService, reviewSvc *service.ReviewService, queries *generated.Queries) *PublicProductDetailHandler {
	return &PublicProductDetailHandler{productSvc: productSvc, reviewSvc: reviewSvc, queries: queries}
}

func (h *PublicProductDetailHandler) Show(c echo.Context) error {
	ctx := c.Request().Context()
	slug := c.Param("slug")

	product, err := h.productSvc.GetBySlug(ctx, slug)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Produk tidak ditemukan")
	}

	images, _ := h.queries.ListProductImages(ctx, product.IDProduk)

	reviews, _ := h.reviewSvc.ListByProduct(ctx, product.IDProduk, 10, 0)

	customerName, _ := c.Get("customer_nama").(string)
	var cartCount int64
	if cc, ok := c.Get("cart_count").(int64); ok {
		cartCount = cc
	}
	csrfToken, _ := c.Get("csrf_token").(string)

	return render(c, http.StatusOK, public.ProductDetailPage(product, images, reviews, customerName, cartCount, csrfToken))
}
