package handler

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/public"
)

type CustomerAuthHandler struct {
	auth  *service.CustomerAuthService
	store sessions.Store
}

func NewCustomerAuthHandler(auth *service.CustomerAuthService, store sessions.Store) *CustomerAuthHandler {
	return &CustomerAuthHandler{auth: auth, store: store}
}

func (h *CustomerAuthHandler) ShowLogin(c echo.Context) error {
	csrfToken, _ := c.Get("csrf_token").(string)
	flash := middleware.GetCustomerFlash(h.store, c.Request(), c.Response())
	return render(c, http.StatusOK, public.LoginPage(csrfToken, flash))
}

func (h *CustomerAuthHandler) ShowRegister(c echo.Context) error {
	csrfToken, _ := c.Get("csrf_token").(string)
	flash := middleware.GetCustomerFlash(h.store, c.Request(), c.Response())
	return render(c, http.StatusOK, public.RegisterPage(csrfToken, flash))
}

func (h *CustomerAuthHandler) ProcessLogin(c echo.Context) error {
	email := c.FormValue("email")
	password := c.FormValue("password")

	customer, err := h.auth.Login(c.Request().Context(), email, password)
	if err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Email atau password salah")
		return c.Redirect(http.StatusFound, "/login")
	}

	sess, _ := h.store.Get(c.Request(), middleware.CustomerSessionName)
	sess.Values[middleware.CustomerSessionID] = customer.ID
	sess.Values[middleware.CustomerSessionEmail] = customer.Email
	sess.Values[middleware.CustomerSessionNama] = customer.NamaLengkap
	sess.Save(c.Request(), c.Response())

	return c.Redirect(http.StatusFound, "/")
}

func (h *CustomerAuthHandler) ProcessRegister(c echo.Context) error {
	email := c.FormValue("email")
	password := c.FormValue("password")
	namaLengkap := c.FormValue("nama_lengkap")
	phone := c.FormValue("phone")

	id, err := h.auth.Register(c.Request().Context(), email, password, namaLengkap, phone)
	if err != nil {
		middleware.SetCustomerFlash(h.store, c.Request(), c.Response(), "Gagal registrasi: "+err.Error())
		return c.Redirect(http.StatusFound, "/register")
	}

	// Auto-login after register
	sess, _ := h.store.Get(c.Request(), middleware.CustomerSessionName)
	sess.Values[middleware.CustomerSessionID] = int32(id)
	sess.Values[middleware.CustomerSessionEmail] = email
	sess.Values[middleware.CustomerSessionNama] = namaLengkap
	sess.Save(c.Request(), c.Response())

	return c.Redirect(http.StatusFound, "/")
}

func (h *CustomerAuthHandler) Logout(c echo.Context) error {
	sess, _ := h.store.Get(c.Request(), middleware.CustomerSessionName)
	sess.Options.MaxAge = -1
	sess.Save(c.Request(), c.Response())
	return c.Redirect(http.StatusFound, "/")
}
