package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	repo "github.com/odundlaw/go-ecommerce/internal/adapters/postgresql/sqlc"
	"github.com/odundlaw/go-ecommerce/internal/orders"
	"github.com/odundlaw/go-ecommerce/internal/products"
)

func (app *Application) mount() http.Handler {
	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all is good"))
	})

	productService := products.NewService(repo.New(app.conn))
	productHandler := products.NewHandler(productService)

	orderService := orders.NewService(repo.New(app.conn), app.conn)
	orderHandler := orders.NewHandler(orderService)

	r.Route("/products", func(r chi.Router) {
		r.Get("/", productHandler.ListProducts)
		r.Get("/{productID}", productHandler.GetProductByID)
	})

	r.Post("/orders", orderHandler.PlaceOrders)

	return r
}

func (app *Application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	log.Printf("server has started at addr %v", app.config.addr)

	return srv.ListenAndServe()
}

type Application struct {
	config Config
	conn   *pgx.Conn
}

type Config struct {
	addr string
	db   DBConfig
}

type DBConfig struct {
	dsn string // username password details
}
