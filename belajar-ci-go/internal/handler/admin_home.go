package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/templates/admin"
)

type AdminHomeHandler struct{}

func NewAdminHomeHandler() *AdminHomeHandler {
	return &AdminHomeHandler{}
}

func (h *AdminHomeHandler) Index(c echo.Context) error {
	username, _ := c.Get("username").(string)
	csrfToken, _ := c.Get("csrf_token").(string)
	return render(c, http.StatusOK, admin.HomePage(username, csrfToken))
}
