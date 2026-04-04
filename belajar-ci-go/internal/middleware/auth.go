package middleware

import (
	"net/http"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

const (
	SessionName    = "belajar-ci-session"
	SessionUserID  = "user_id"
	SessionUser    = "username"
	SessionLevel   = "level"
)

type AuthMiddleware struct {
	Store sessions.Store
}

func NewAuthMiddleware(store sessions.Store) *AuthMiddleware {
	return &AuthMiddleware{Store: store}
}

func (a *AuthMiddleware) RequireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		sess, err := a.Store.Get(c.Request(), SessionName)
		if err != nil || sess.Values[SessionUser] == nil {
			return c.Redirect(http.StatusFound, "/admin/login")
		}
		c.Set("username", sess.Values[SessionUser])
		c.Set("user_id", sess.Values[SessionUserID])
		c.Set("level", sess.Values[SessionLevel])
		return next(c)
	}
}

func GetFlash(store sessions.Store, r *http.Request, w http.ResponseWriter) string {
	sess, err := store.Get(r, SessionName)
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

func SetFlash(store sessions.Store, r *http.Request, w http.ResponseWriter, message string) {
	sess, _ := store.Get(r, SessionName)
	sess.AddFlash(message)
	sess.Save(r, w)
}
