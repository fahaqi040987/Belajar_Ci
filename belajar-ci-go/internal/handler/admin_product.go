package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/admin"
)

func generateSlug(name, existing string) string {
	if existing != "" {
		return existing
	}
	s := strings.ToLower(name)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "/", "-")
	return fmt.Sprintf("%s-%d", s, time.Now().Unix())
}

type AdminProductHandler struct {
	svc   *service.ProductService
	store sessions.Store
}

func NewAdminProductHandler(svc *service.ProductService, store sessions.Store) *AdminProductHandler {
	return &AdminProductHandler{svc: svc, store: store}
}

func (h *AdminProductHandler) List(c echo.Context) error {
	products, err := h.svc.List(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)
	flash := middleware.GetFlash(h.store, c.Request(), c.Response())
	return render(c, http.StatusOK, admin.ProductListPage(products, username, csrfToken, flash))
}

func (h *AdminProductHandler) CreateForm(c echo.Context) error {
	categories, _ := h.svc.Categories(c.Request().Context())
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)
	return render(c, http.StatusOK, admin.ProductFormPage("Tambah Produk", "/admin/produk/tambah", nil, categories, username, csrfToken, ""))
}

func (h *AdminProductHandler) Create(c echo.Context) error {
	harga, _ := strconv.Atoi(c.FormValue("harga"))
	kategori, _ := strconv.Atoi(c.FormValue("id_kategori"))
	stok, _ := strconv.Atoi(c.FormValue("stok"))
	beratGram, _ := strconv.Atoi(c.FormValue("berat_gram"))

	image, _ := c.FormFile("gambar")

	input := service.CreateProductInput{
		IDKategori: int32(kategori),
		NamaProduk: c.FormValue("nama_produk"),
		Kode:       c.FormValue("kode"),
		Harga:      int32(harga),
		Dimensi:    c.FormValue("dimensi"),
		Warna:      c.FormValue("warna"),
		Material:   c.FormValue("material"),
		Keterangan: c.FormValue("keterangan"),
		Stok:       int32(stok),
		BeratGram:  int32(beratGram),
		Brand:      c.FormValue("brand"),
		Slug:       generateSlug(c.FormValue("nama_produk"), c.FormValue("slug")),
		Image:      image,
	}

	if _, err := h.svc.Create(c.Request().Context(), input); err != nil {
		middleware.SetFlash(h.store, c.Request(), c.Response(), "Gagal menambah produk: "+err.Error())
		return c.Redirect(http.StatusFound, "/admin/produk/tambah")
	}

	middleware.SetFlash(h.store, c.Request(), c.Response(), "Produk berhasil ditambahkan")
	return c.Redirect(http.StatusFound, "/admin/produk")
}

func (h *AdminProductHandler) EditForm(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	product, err := h.svc.Get(c.Request().Context(), int32(id))
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Produk tidak ditemukan")
	}
	categories, _ := h.svc.Categories(c.Request().Context())
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)
	flash := middleware.GetFlash(h.store, c.Request(), c.Response())
	return render(c, http.StatusOK, admin.ProductFormPage("Edit Produk", fmt.Sprintf("/admin/produk/edit/%d", id), &product, categories, username, csrfToken, flash))
}

func (h *AdminProductHandler) Update(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	harga, _ := strconv.Atoi(c.FormValue("harga"))
	kategori, _ := strconv.Atoi(c.FormValue("id_kategori"))
	stok, _ := strconv.Atoi(c.FormValue("stok"))
	beratGram, _ := strconv.Atoi(c.FormValue("berat_gram"))

	image, _ := c.FormFile("gambar")

	input := service.UpdateProductInput{
		IDKategori: int32(kategori),
		NamaProduk: c.FormValue("nama_produk"),
		Kode:       c.FormValue("kode"),
		Harga:      int32(harga),
		Dimensi:    c.FormValue("dimensi"),
		Warna:      c.FormValue("warna"),
		Material:   c.FormValue("material"),
		Keterangan: c.FormValue("keterangan"),
		Stok:       int32(stok),
		BeratGram:  int32(beratGram),
		Brand:      c.FormValue("brand"),
		Slug:       generateSlug(c.FormValue("nama_produk"), c.FormValue("slug")),
		Image:      image,
	}

	if err := h.svc.Update(c.Request().Context(), int32(id), input); err != nil {
		middleware.SetFlash(h.store, c.Request(), c.Response(), "Gagal update produk: "+err.Error())
		return c.Redirect(http.StatusFound, fmt.Sprintf("/admin/produk/edit/%d", id))
	}

	middleware.SetFlash(h.store, c.Request(), c.Response(), "Produk berhasil diupdate")
	return c.Redirect(http.StatusFound, "/admin/produk")
}

func (h *AdminProductHandler) Delete(c echo.Context) error {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.Delete(c.Request().Context(), int32(id)); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}
	return c.NoContent(http.StatusOK)
}
