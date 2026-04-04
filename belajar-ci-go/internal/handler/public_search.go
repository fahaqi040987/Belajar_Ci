package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type PublicSearchHandler struct {
	search      *service.SearchService
	categorySvc *service.CategoryService
}

func NewPublicSearchHandler(search *service.SearchService, categorySvc *service.CategoryService) *PublicSearchHandler {
	return &PublicSearchHandler{search: search, categorySvc: categorySvc}
}

func (h *PublicSearchHandler) Index(c echo.Context) error {
	ctx := c.Request().Context()

	q := c.QueryParam("q")
	categoryID, _ := strconv.Atoi(c.QueryParam("category_id"))
	minPrice, _ := strconv.Atoi(c.QueryParam("min_price"))
	maxPrice, _ := strconv.Atoi(c.QueryParam("max_price"))
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}

	perPage := int32(12)
	params := service.SearchParams{
		SearchTerm: q,
		CategoryID: int32(categoryID),
		MinPrice:   int32(minPrice),
		MaxPrice:   int32(maxPrice),
		Page:       int32(page),
		PerPage:    perPage,
	}

	results, total, err := h.search.Search(ctx, params)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	categories, _ := h.categorySvc.List(ctx)

	totalPages := int(total) / int(perPage)
	if int(total)%int(perPage) > 0 {
		totalPages++
	}

	customerName, _ := c.Get("customer_nama").(string)
	var cartCount int64
	if cc, ok := c.Get("cart_count").(int64); ok {
		cartCount = cc
	}

	return render(c, http.StatusOK, public.SearchPage(results, categories, q, int32(categoryID), totalPages, page, customerName, cartCount))
}

func (h *PublicSearchHandler) Autocomplete(c echo.Context) error {
	q := c.QueryParam("q")
	if q == "" {
		return c.JSON(http.StatusOK, []interface{}{})
	}

	results, err := h.search.Autocomplete(c.Request().Context(), q)
	if err != nil {
		return c.JSON(http.StatusOK, []interface{}{})
	}

	return c.JSON(http.StatusOK, results)
}
