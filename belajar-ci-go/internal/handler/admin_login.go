package handler

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/templates/admin"
)

type AdminLoginHandler struct {
	auth  *service.AuthService
	store sessions.Store
}

func NewAdminLoginHandler(auth *service.AuthService, store sessions.Store) *AdminLoginHandler {
	return &AdminLoginHandler{auth: auth, store: store}
}

func (h *AdminLoginHandler) ShowForm(c echo.Context) error {
	csrfToken, _ := c.Get("csrf_token").(string)
	flash := middleware.GetFlash(h.store, c.Request(), c.Response())
	return render(c, http.StatusOK, admin.LoginPage(csrfToken, flash))
}

func (h *AdminLoginHandler) ProcessLogin(c echo.Context) error {
	username := c.FormValue("username")
	password := c.FormValue("password")

	user, err := h.auth.Login(c.Request().Context(), username, password)
	if err != nil {
		csrfToken, _ := c.Get("csrf_token").(string)
		return render(c, http.StatusOK, admin.LoginPage(csrfToken, "Username atau password salah"))
	}

	sess, _ := h.store.Get(c.Request(), middleware.SessionName)
	sess.Values[middleware.SessionUserID] = user.ID
	sess.Values[middleware.SessionUser] = user.Username
	sess.Values[middleware.SessionLevel] = user.Level
	sess.Save(c.Request(), c.Response())

	return c.Redirect(http.StatusFound, "/admin")
}

func (h *AdminLoginHandler) Logout(c echo.Context) error {
	sess, _ := h.store.Get(c.Request(), middleware.SessionName)
	sess.Options.MaxAge = -1
	sess.Save(c.Request(), c.Response())
	return c.Redirect(http.StatusFound, "/admin/login")
}
