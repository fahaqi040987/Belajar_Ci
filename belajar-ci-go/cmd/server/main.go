package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/config"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/database"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/handler"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/payment"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/router"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/service"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/upload"
)

func main() {
	godotenv.Load()

	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Konfigurasi tidak valid: %v", err)
	}

	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	queries := generated.New(db)
	store := sessions.NewCookieStore([]byte(cfg.SessionSecret))
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400,
		HttpOnly: true,
		Secure:   cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	}
	uploader := upload.New(cfg.UploadDir, cfg.UploadMaxSize)

	os.MkdirAll(cfg.UploadDir, 0755)

	// Services
	authSvc := service.NewAuthService(queries)
	customerAuthSvc := service.NewCustomerAuthService(queries)
	productSvc := service.NewProductService(queries, uploader)
	categorySvc := service.NewCategoryService(queries)
	userSvc := service.NewUserService(queries)
	searchSvc := service.NewSearchService(queries)
	cartSvc := service.NewCartService(queries)
	addressSvc := service.NewAddressService(queries)
	orderSvc := service.NewOrderService(queries, db)
	reviewSvc := service.NewReviewService(queries)
	bannerSvc := service.NewBannerService(queries, uploader)

	snap := payment.NewSnap(cfg.MidtransServerKey, cfg.MidtransClientKey, cfg.MidtransProduction)
	if !snap.Enabled() {
		log.Println("PERINGATAN: MIDTRANS_SERVER_KEY/MIDTRANS_CLIENT_KEY belum di-set — pembayaran online dinonaktifkan")
	} else {
		mode := "sandbox"
		if snap.IsProduction() {
			mode = "production"
		}
		log.Printf("Payment gateway Midtrans aktif (%s)", mode)
	}

	// Handlers
	handlers := &router.Handlers{
		PublicHome:          handler.NewPublicHomeHandler(productSvc, categorySvc, bannerSvc),
		PublicProduct:       handler.NewPublicProductHandler(productSvc),
		PublicProductDetail: handler.NewPublicProductDetailHandler(productSvc, reviewSvc, queries),
		PublicSearch:        handler.NewPublicSearchHandler(searchSvc, categorySvc),
		PublicAbout:         handler.NewPublicAboutHandler(),
		PublicBlog:          handler.NewPublicBlogHandler(queries),
		PublicContact:       handler.NewPublicContactHandler(),
		CustomerAuth:        handler.NewCustomerAuthHandler(customerAuthSvc, store),
		Cart:                handler.NewCartHandler(cartSvc, store),
		Checkout:            handler.NewCheckoutHandler(cartSvc, addressSvc, orderSvc, store),
		Payment:             handler.NewPaymentHandler(orderSvc, customerAuthSvc, snap, store, cfg.BaseURL),
		CustomerDashboard:   handler.NewCustomerDashboardHandler(orderSvc, customerAuthSvc, addressSvc, store),
		AdminLogin:          handler.NewAdminLoginHandler(authSvc, store),
		AdminHome:           handler.NewAdminHomeHandler(),
		AdminProduct:        handler.NewAdminProductHandler(productSvc, store),
		AdminCategory:       handler.NewAdminCategoryHandler(categorySvc, store),
		AdminUser:           handler.NewAdminUserHandler(userSvc, store),
		AdminOrder:          handler.NewAdminOrderHandler(orderSvc, store),
	}

	e := echo.New()
	e.HideBanner = true
	e.Use(echomw.Logger())
	e.Use(echomw.Recover())

	router.Setup(e, handlers, store)

	go func() {
		addr := ":" + cfg.ServerPort
		log.Printf("Server starting on %s", addr)
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		log.Fatal(err)
	}
	log.Println("Server stopped")
}
