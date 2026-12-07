package router

import (
	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"

	"github.com/fajarardhihaqi/belajar-ci-go/internal/handler"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/middleware"
)

type Handlers struct {
	PublicHome          *handler.PublicHomeHandler
	PublicProduct       *handler.PublicProductHandler
	PublicProductDetail *handler.PublicProductDetailHandler
	PublicSearch        *handler.PublicSearchHandler
	PublicAbout         *handler.PublicAboutHandler
	PublicBlog          *handler.PublicBlogHandler
	PublicContact       *handler.PublicContactHandler
	CustomerAuth        *handler.CustomerAuthHandler
	Cart                *handler.CartHandler
	Checkout            *handler.CheckoutHandler
	Payment             *handler.PaymentHandler
	CustomerDashboard   *handler.CustomerDashboardHandler
	AdminLogin          *handler.AdminLoginHandler
	AdminHome           *handler.AdminHomeHandler
	AdminProduct        *handler.AdminProductHandler
	AdminCategory       *handler.AdminCategoryHandler
	AdminUser           *handler.AdminUserHandler
	AdminOrder          *handler.AdminOrderHandler
}

func Setup(e *echo.Echo, h *Handlers, store sessions.Store) {
	authMW := middleware.NewAuthMiddleware(store)
	customerMW := middleware.NewCustomerAuthMiddleware(store)
	csrfMW := middleware.CSRFMiddleware(store)

	// Static files
	e.Static("/static", "static")

	// Webhook payment gateway (server-to-server, tanpa CSRF, diverifikasi signature)
	e.POST("/payment/notification", h.Payment.Notification)

	// Public routes (with optional customer auth for navbar)
	pub := e.Group("", customerMW.OptionalCustomerAuth)
	pub.GET("/", h.PublicHome.Index)
	pub.GET("/product", h.PublicProduct.Index)
	pub.GET("/product/:slug", h.PublicProductDetail.Show)
	pub.GET("/search", h.PublicSearch.Index)
	pub.GET("/search/autocomplete", h.PublicSearch.Autocomplete)
	pub.GET("/about", h.PublicAbout.Index)
	pub.GET("/blog", h.PublicBlog.Index)
	pub.GET("/contact", h.PublicContact.Index)
	pub.GET("/cart/count", h.Cart.CartCount) // public so HTMX badge works for guests

	// Customer auth (CSRF, optional customer context)
	custAuth := e.Group("", csrfMW, customerMW.OptionalCustomerAuth)
	custAuth.GET("/login", h.CustomerAuth.ShowLogin)
	custAuth.POST("/login", h.CustomerAuth.ProcessLogin)
	custAuth.GET("/register", h.CustomerAuth.ShowRegister)
	custAuth.POST("/register", h.CustomerAuth.ProcessRegister)
	custAuth.POST("/logout", h.CustomerAuth.Logout)

	// Customer protected routes
	cust := e.Group("", csrfMW, customerMW.RequireCustomerAuth)
	cust.GET("/cart", h.Cart.ShowCart)
	cust.POST("/cart/add", h.Cart.AddItem)
	cust.POST("/cart/update", h.Cart.UpdateQty)
	cust.DELETE("/cart/:id", h.Cart.RemoveItem)
	cust.GET("/checkout", h.Checkout.ShowCheckout)
	cust.POST("/checkout", h.Checkout.ProcessCheckout)
	cust.GET("/payment/:order_code", h.Payment.ShowPayment)

	// Customer dashboard
	cust.GET("/dashboard", h.CustomerDashboard.Dashboard)
	cust.GET("/dashboard/orders", h.CustomerDashboard.Orders)
	cust.GET("/dashboard/orders/:order_code", h.CustomerDashboard.OrderDetail)
	cust.GET("/dashboard/profile", h.CustomerDashboard.ShowProfile)
	cust.POST("/dashboard/profile", h.CustomerDashboard.UpdateProfile)
	cust.GET("/dashboard/addresses", h.CustomerDashboard.ShowAddresses)
	cust.POST("/dashboard/addresses", h.CustomerDashboard.CreateAddress)
	cust.DELETE("/dashboard/addresses/:id", h.CustomerDashboard.DeleteAddress)
	cust.POST("/dashboard/addresses/:id/default", h.CustomerDashboard.SetDefaultAddress)

	// Admin auth (CSRF but no auth middleware)
	adminAuth := e.Group("", csrfMW)
	adminAuth.GET("/admin/login", h.AdminLogin.ShowForm)
	adminAuth.POST("/admin/login", h.AdminLogin.ProcessLogin)

	// Admin protected routes
	admin := e.Group("/admin", csrfMW, authMW.RequireAuth)
	admin.POST("/logout", h.AdminLogin.Logout)
	admin.GET("", h.AdminHome.Index)

	// Admin Produk
	admin.GET("/produk", h.AdminProduct.List)
	admin.GET("/produk/tambah", h.AdminProduct.CreateForm)
	admin.POST("/produk/tambah", h.AdminProduct.Create)
	admin.GET("/produk/edit/:id", h.AdminProduct.EditForm)
	admin.POST("/produk/edit/:id", h.AdminProduct.Update)
	admin.DELETE("/produk/:id", h.AdminProduct.Delete)

	// Admin Kategori
	admin.GET("/kategori", h.AdminCategory.List)
	admin.GET("/kategori/tambah", h.AdminCategory.CreateForm)
	admin.POST("/kategori/tambah", h.AdminCategory.Create)
	admin.GET("/kategori/edit/:id", h.AdminCategory.EditForm)
	admin.POST("/kategori/edit/:id", h.AdminCategory.Update)
	admin.DELETE("/kategori/:id", h.AdminCategory.Delete)

	// Admin User
	admin.GET("/user", h.AdminUser.List)
	admin.GET("/user/tambah", h.AdminUser.CreateForm)
	admin.POST("/user/tambah", h.AdminUser.Create)
	admin.GET("/user/edit/:id", h.AdminUser.EditForm)
	admin.POST("/user/edit/:id", h.AdminUser.Update)
	admin.DELETE("/user/:id", h.AdminUser.Delete)

	// Admin Order
	admin.GET("/order", h.AdminOrder.List)
	admin.GET("/order/:id", h.AdminOrder.Detail)
	admin.POST("/order/:id/status", h.AdminOrder.UpdateStatus)
}
