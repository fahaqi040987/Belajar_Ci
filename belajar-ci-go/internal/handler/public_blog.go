package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type PublicBlogHandler struct {
	queries *generated.Queries
}

func NewPublicBlogHandler(q *generated.Queries) *PublicBlogHandler {
	return &PublicBlogHandler{queries: q}
}

func (h *PublicBlogHandler) Index(c echo.Context) error {
	blogs, err := h.queries.ListPublishedBlogs(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	customerName, _ := c.Get("customer_nama").(string)
	var cartCount int64
	if cc, ok := c.Get("cart_count").(int64); ok {
		cartCount = cc
	}
	return render(c, http.StatusOK, public.BlogPage(blogs, customerName, cartCount))
}
