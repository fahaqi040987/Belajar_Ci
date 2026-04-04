package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/admin"
)

type AdminCategoryHandler struct {
	svc   *service.CategoryService
	store sessions.Store
}

func NewAdminCategoryHandler(svc *service.CategoryService, store sessions.Store) *AdminCategoryHandler {
	return &AdminCategoryHandler{svc: svc, store: store}
}

func (h *AdminCategoryHandler) List(c echo.Context) error {
	rows, err := h.svc.List(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	// Convert ListCategoriesRow to Kategori for template compatibility
	categories := make([]generated.Kategori, len(rows))
	for i, r := range rows {
		categories[i] = generated.Kategori{
			IDKategori:   r.IDKategori,
			NamaKategori: r.NamaKategori,
		}
	}
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)
	flash := middleware.GetFlash(h.store, c.Request(), c.Response())
	return render(c, http.StatusOK, admin.CategoryListPage(categories, username, csrfToken, flash))
}

func (h *AdminCategoryHandler) CreateForm(c echo.Context) error {
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)
	return render(c, http.StatusOK, admin.CategoryFormPage("Tambah Kategori", "/admin/kategori/tambah", nil, username, csrfToken))
}

func (h *AdminCategoryHandler) Create(c echo.Context) error {
	name := c.FormValue("nama_kategori")
	if _, err := h.svc.Create(c.Request().Context(), name); err != nil {
		middleware.SetFlash(h.store, c.Request(), c.Response(), "Gagal menambah kategori: "+err.Error())
		return c.Redirect(http.StatusFound, "/admin/kategori/tambah")
	}
	middleware.SetFlash(h.store, c.Request(), c.Response(), "Kategori berhasil ditambahkan")
	return c.Redirect(http.StatusFound, "/admin/kategori")
}

func (h *AdminCategoryHandler) EditForm(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	row, err := h.svc.Get(c.Request().Context(), int32(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Kategori tidak ditemukan")
	}
	// Convert GetCategoryRow to Kategori for template compatibility
	category := generated.Kategori{
		IDKategori:   row.IDKategori,
		NamaKategori: row.NamaKategori,
	}
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)
	return render(c, http.StatusOK, admin.CategoryFormPage("Edit Kategori", fmt.Sprintf("/admin/kategori/edit/%d", id), &category, username, csrfToken))
}

func (h *AdminCategoryHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	name := c.FormValue("nama_kategori")
	if err := h.svc.Update(c.Request().Context(), int32(id), name); err != nil {
		middleware.SetFlash(h.store, c.Request(), c.Response(), "Gagal update kategori: "+err.Error())
		return c.Redirect(http.StatusFound, fmt.Sprintf("/admin/kategori/edit/%d", id))
	}
	middleware.SetFlash(h.store, c.Request(), c.Response(), "Kategori berhasil diupdate")
	return c.Redirect(http.StatusFound, "/admin/kategori")
}

func (h *AdminCategoryHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.Delete(c.Request().Context(), int32(id)); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusOK)
}
