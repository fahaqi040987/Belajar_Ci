package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

const csrfTokenKey = "csrf_token"

func CSRFMiddleware(store sessions.Store) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			sess, _ := store.Get(c.Request(), SessionName)

			// Generate token if not exists
			if sess.Values[csrfTokenKey] == nil {
				token := generateToken()
				sess.Values[csrfTokenKey] = token
				sess.Save(c.Request(), c.Response())
			}

			// Make token available to templates
			c.Set("csrf_token", sess.Values[csrfTokenKey])

			// Validate on state-changing methods
			if c.Request().Method == http.MethodPost ||
				c.Request().Method == http.MethodPut ||
				c.Request().Method == http.MethodDelete {
				formToken := c.FormValue("_csrf")
				if formToken == "" {
					formToken = c.Request().Header.Get("X-CSRF-Token")
				}
				sessionToken, _ := sess.Values[csrfTokenKey].(string)
				if formToken != sessionToken {
					return c.String(http.StatusForbidden, "Invalid CSRF token")
				}
			}

			return next(c)
		}
	}
}

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}
