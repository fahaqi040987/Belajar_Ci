package middleware

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

const (
	CustomerSessionName  = "customer-session"
	CustomerSessionID    = "customer_id"
	CustomerSessionEmail = "customer_email"
	CustomerSessionNama  = "customer_nama"
)

type CustomerAuthMiddleware struct {
	Store sessions.Store
}

func NewCustomerAuthMiddleware(store sessions.Store) *CustomerAuthMiddleware {
	return &CustomerAuthMiddleware{Store: store}
}

func (m *CustomerAuthMiddleware) RequireCustomerAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		sess, err := m.Store.Get(c.Request(), CustomerSessionName)
		if err != nil || sess.Values[CustomerSessionID] == nil {
			return c.Redirect(http.StatusFound, "/login")
		}
		c.Set("customer_id", sess.Values[CustomerSessionID])
		c.Set("customer_email", sess.Values[CustomerSessionEmail])
		c.Set("customer_nama", sess.Values[CustomerSessionNama])
		return next(c)
	}
}

func (m *CustomerAuthMiddleware) OptionalCustomerAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		sess, err := m.Store.Get(c.Request(), CustomerSessionName)
		if err == nil && sess.Values[CustomerSessionID] != nil {
			c.Set("customer_id", sess.Values[CustomerSessionID])
			c.Set("customer_email", sess.Values[CustomerSessionEmail])
			c.Set("customer_nama", sess.Values[CustomerSessionNama])
		}
		return next(c)
	}
}

func GetCustomerFlash(store sessions.Store, r *http.Request, w http.ResponseWriter) string {
	sess, err := store.Get(r, CustomerSessionName)
	if err != nil {
		return ""
	}
	flashes := sess.Flashes()
	if len(flashes) == 0 {
		return ""
	}
	sess.Save(r, w)
	if msg, ok := flashes[0].(string); ok {
		return msg
	}
	return ""
}

func SetCustomerFlash(store sessions.Store, r *http.Request, w http.ResponseWriter, message string) {
	sess, _ := store.Get(r, CustomerSessionName)
	sess.AddFlash(message)
	sess.Save(r, w)
}
