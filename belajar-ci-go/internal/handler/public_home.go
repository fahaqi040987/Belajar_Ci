package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type PublicHomeHandler struct {
	productSvc  *service.ProductService
	categorySvc *service.CategoryService
	bannerSvc   *service.BannerService
}

func NewPublicHomeHandler(p *service.ProductService, c *service.CategoryService, b *service.BannerService) *PublicHomeHandler {
	return &PublicHomeHandler{productSvc: p, categorySvc: c, bannerSvc: b}
}

func (h *PublicHomeHandler) Index(c echo.Context) error {
	ctx := c.Request().Context()

	banners, _ := h.bannerSvc.ListActive(ctx)

	flashSaleProducts, _ := h.productSvc.ListFlashSale(ctx, 8)

	newestProducts, _ := h.productSvc.ListNewest(ctx, 8)

	topSellingProducts, _ := h.productSvc.ListTopSelling(ctx, 8)

	categories, _ := h.categorySvc.List(ctx)

	customerName, _ := c.Get("customer_nama").(string)
	var cartCount int64
	if cc, ok := c.Get("cart_count").(int64); ok {
		cartCount = cc
	}

	return render(c, http.StatusOK, public.HomePage(banners, categories, flashSaleProducts, newestProducts, topSellingProducts, customerName, cartCount))
}
