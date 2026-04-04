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

type AdminUserHandler struct {
	svc   *service.UserService
	store sessions.Store
}

func NewAdminUserHandler(svc *service.UserService, store sessions.Store) *AdminUserHandler {
	return &AdminUserHandler{svc: svc, store: store}
}

func (h *AdminUserHandler) List(c echo.Context) error {
	users, err := h.svc.List(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)
	flash := middleware.GetFlash(h.store, c.Request(), c.Response())
	return render(c, http.StatusOK, admin.UserListPage(users, username, csrfToken, flash))
}

func (h *AdminUserHandler) CreateForm(c echo.Context) error {
	levels, _ := h.svc.Levels(c.Request().Context())
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)
	return render(c, http.StatusOK, admin.UserFormPage("Tambah User", "/admin/user/tambah", nil, levels, username, csrfToken))
}

func (h *AdminUserHandler) Create(c echo.Context) error {
	levelID, _ := strconv.Atoi(c.FormValue("id_level"))
	uname := c.FormValue("username")
	password := c.FormValue("password")

	if _, err := h.svc.Create(c.Request().Context(), int32(levelID), uname, password); err != nil {
		middleware.SetFlash(h.store, c.Request(), c.Response(), "Gagal menambah user: "+err.Error())
		return c.Redirect(http.StatusFound, "/admin/user/tambah")
	}
	middleware.SetFlash(h.store, c.Request(), c.Response(), "User berhasil ditambahkan")
	return c.Redirect(http.StatusFound, "/admin/user")
}

func (h *AdminUserHandler) EditForm(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	user, err := h.svc.Get(c.Request().Context(), int32(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "User tidak ditemukan")
	}
	levels, _ := h.svc.Levels(c.Request().Context())
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)
	return render(c, http.StatusOK, admin.UserFormPage("Edit User", fmt.Sprintf("/admin/user/edit/%d", id), &user, levels, username, csrfToken))
}

func (h *AdminUserHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	levelID, _ := strconv.Atoi(c.FormValue("id_level"))
	uname := c.FormValue("username")
	password := c.FormValue("password")

	if err := h.svc.Update(c.Request().Context(), int32(id), int32(levelID), uname); err != nil {
		middleware.SetFlash(h.store, c.Request(), c.Response(), "Gagal update user: "+err.Error())
		return c.Redirect(http.StatusFound, fmt.Sprintf("/admin/user/edit/%d", id))
	}

	if password != "" {
		h.svc.UpdatePassword(c.Request().Context(), int32(id), password)
	}

	middleware.SetFlash(h.store, c.Request(), c.Response(), "User berhasil diupdate")
	return c.Redirect(http.StatusFound, "/admin/user")
}

func (h *AdminUserHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.Delete(c.Request().Context(), int32(id)); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusOK)
}
