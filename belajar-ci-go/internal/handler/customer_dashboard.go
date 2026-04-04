package handler

import (
	"net/http"
	"strconv"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/customer"
)

type CustomerDashboardHandler struct {
	orderSvc       *service.OrderService
	customerAuthSvc *service.CustomerAuthService
	addressSvc     *service.AddressService
	store          sessions.Store
}

func NewCustomerDashboardHandler(orderSvc *service.OrderService, customerAuthSvc *service.CustomerAuthService, addressSvc *service.AddressService, store sessions.Store) *CustomerDashboardHandler {
	return &CustomerDashboardHandler{orderSvc: orderSvc, customerAuthSvc: customerAuthSvc, addressSvc: addressSvc, store: store}
}

func (h *CustomerDashboardHandler) Dashboard(c echo.Context) error {
	customerName, _ := c.Get("customer_nama").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	return render(c, http.StatusOK, customer.DashboardPage(customerName, 0, csrfToken))
}

func (h *CustomerDashboardHandler) Orders(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	customerName, _ := c.Get("customer_nama").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit := int32(10)
	offset := int32((page - 1)) * limit

	orders, err := h.orderSvc.ListByCustomer(c.Request().Context(), customerID, limit, offset)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return render(c, http.StatusOK, customer.OrdersPage(orders, customerName, 0, csrfToken))
}

func (h *CustomerDashboardHandler) OrderDetail(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	customerName, _ := c.Get("customer_nama").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	orderCode := c.Param("order_code")

	order, err := h.orderSvc.GetByCode(c.Request().Context(), orderCode)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Pesanan tidak ditemukan")
	}

	if order.CustomerID != customerID {
		return echo.NewHTTPError(http.StatusForbidden, "Akses ditolak")
	}

	items, _ := h.orderSvc.GetItems(c.Request().Context(), order.ID)

	return render(c, http.StatusOK, customer.OrderDetailPage(order, items, customerName, 0, csrfToken))
}

func (h *CustomerDashboardHandler) ShowProfile(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	customerName, _ := c.Get("customer_nama").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	profile, err := h.customerAuthSvc.GetProfile(c.Request().Context(), customerID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	flash := middleware.GetCustomerFlash(h.store, c.Request(), c.Response())

	return render(c, http.StatusOK, customer.ProfilePage(profile, customerName, 0, csrfToken, flash))
}

func (h *CustomerDashboardHandler) UpdateProfile(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)

	namaLengkap := c.FormValue("nama_lengkap")
	phone := c.FormValue("phone")

	if err := h.customerAuthSvc.UpdateProfile(c.Request().Context(), customerID, namaLengkap, phone); err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Gagal update profil: "+err.Error())
		return c.Redirect(http.StatusFound, "/dashboard/profile")
	}

	// Update session name
	sess, _ := h.store.Get(c.Request(), middleware.CustomerSessionName)
	sess.Values[middleware.CustomerSessionNama] = namaLengkap
	sess.Save(c.Request(), c.Response())

	middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Profil berhasil diupdate")
	return c.Redirect(http.StatusFound, "/dashboard/profile")
}

func (h *CustomerDashboardHandler) ShowAddresses(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	customerName, _ := c.Get("customer_nama").(string)
	csrfToken, _ := c.Get("csrf_token").(string)

	addresses, err := h.addressSvc.List(c.Request().Context(), customerID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	flash := middleware.GetCustomerFlash(h.store, c.Request(), c.Response())

	return render(c, http.StatusOK, customer.AddressesPage(addresses, customerName, 0, csrfToken, flash))
}

func (h *CustomerDashboardHandler) CreateAddress(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)

	params := generated.CreateAddressParams{
		CustomerID:    customerID,
		Label:         c.FormValue("label"),
		Penerima:      c.FormValue("penerima"),
		Phone:         c.FormValue("phone"),
		Provinsi:      c.FormValue("provinsi"),
		Kota:          c.FormValue("kota"),
		Kecamatan:     c.FormValue("kecamatan"),
		KodePos:       c.FormValue("kode_pos"),
		AlamatLengkap: c.FormValue("alamat_lengkap"),
	}

	if _, err := h.addressSvc.Create(c.Request().Context(), params); err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Gagal menambah alamat: "+err.Error())
	} else {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Alamat berhasil ditambahkan")
	}

	return c.Redirect(http.StatusFound, "/dashboard/addresses")
}

func (h *CustomerDashboardHandler) DeleteAddress(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.addressSvc.Delete(c.Request().Context(), int32(id), customerID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.NoContent(http.StatusOK)
}

func (h *CustomerDashboardHandler) SetDefaultAddress(c echo.Context) error {
	customerID, _ := c.Get("customer_id").(int32)
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.addressSvc.SetDefault(c.Request().Context(), int32(id), customerID); err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Gagal set alamat default: "+err.Error())
	} else {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Alamat default berhasil diubah")
	}

	return c.Redirect(http.StatusFound, "/dashboard/addresses")
}
