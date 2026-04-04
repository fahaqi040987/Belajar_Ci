package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/admin"
)

type AdminOrderHandler struct {
	orderSvc *service.OrderService
	store    sessions.Store
}

func NewAdminOrderHandler(orderSvc *service.OrderService, store sessions.Store) *AdminOrderHandler {
	return &AdminOrderHandler{orderSvc: orderSvc, store: store}
}

func (h *AdminOrderHandler) List(c echo.Context) error {
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit := int32(20)
	offset := int32((page - 1)) * limit

	orders, err := h.orderSvc.ListAdmin(c.Request().Context(), limit, offset)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	flash := middleware.GetFlash(h.store, c.Request(), c.Response())

	return render(c, http.StatusOK, admin.AdminOrderListPage(orders, username, csrfToken, flash))
}

func (h *AdminOrderHandler) Detail(c echo.Context) error {
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	idParam := c.Param("id")
	id, _ := strconv.Atoi(idParam)

	order, err := h.orderSvc.GetByCode(c.Request().Context(), idParam)
	if err != nil && id > 0 {
		// Try fetching by numeric ID using the order service
		// GetByCode failed, so this is likely a numeric ID passed as param
		return echo.NewHTTPError(http.StatusNotFound, "Pesanan tidak ditemukan")
	} else if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Pesanan tidak ditemukan")
	}

	items, _ := h.orderSvc.GetItems(c.Request().Context(), order.ID)
	flash := middleware.GetFlash(h.store, c.Request(), c.Response())

	return render(c, http.StatusOK, admin.AdminOrderDetailPage(order, items, username, csrfToken, flash))
}

func (h *AdminOrderHandler) UpdateStatus(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	status := c.FormValue("status")

	if err := h.orderSvc.UpdateStatus(c.Request().Context(), int32(id), status); err != nil {
		middleware.SetFlash(h.store, c.Request(), c.Response(), "Gagal update status: "+err.Error())
	} else {
		middleware.SetFlash(h.store, c.Request(), c.Response(), "Status pesanan berhasil diupdate")
	}

	return c.Redirect(http.StatusFound, fmt.Sprintf("/admin/order/%d", id))
}
