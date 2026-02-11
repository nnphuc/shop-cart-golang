package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
    "github.com/go-chi/cors"
	"shop-cart-golang/internal/handler"
	"shop-cart-golang/internal/repository"
	"shop-cart-golang/internal/service"
    
    // New Services
    "shop-cart-golang/internal/item"
    "shop-cart-golang/internal/shop"
    "shop-cart-golang/internal/offer"
    "shop-cart-golang/internal/order"
    "shop-cart-golang/internal/payment"
    "shop-cart-golang/internal/user"
)

func main() {
	// Database Connection
	dbConnStr := os.Getenv("DB_CONN_STR")
	if dbConnStr == "" {
		dbConnStr = "postgres://user:password@localhost:5433/shop_cart?sslmode=disable"
	}
    
    jwtSecret := os.Getenv("JWT_SECRET")
    if jwtSecret == "" {
        jwtSecret = "very-secret-key"
    }

    log.Println("Connecting to DB:", dbConnStr)

	db, err := sql.Open("pgx", dbConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// --- Repositories ---
	cartRepo := repository.NewPostgresCartRepository(db)
    shopRepo := shop.NewPostgresRepository(db)
    itemRepo := item.NewPostgresRepository(db)
    offerRepo := offer.NewPostgresRepository(db)
    orderRepo := order.NewPostgresRepository(db)
    userRepo := user.NewPostgresRepository(db)

	// --- Schema Initialization ---
    // Helper to init schema
    initSchema(db, cartRepo, shopRepo, itemRepo, offerRepo, orderRepo, userRepo)

	// --- Services ---
	cartSvc := service.NewCartService(cartRepo)
    shopSvc := shop.NewService(shopRepo)
    itemSvc := item.NewService(itemRepo)
    offerSvc := offer.NewService(offerRepo)
    paymentSvc := payment.NewService()
    userSvc := user.NewService(userRepo, jwtSecret)
    
    // Order Service needs dependencies
    orderSvc := order.NewService(orderRepo, cartSvc, offerSvc, paymentSvc)

	// --- Handlers ---
	cartHandler := handler.NewCartHandler(cartSvc)
    shopHandler := shop.NewHandler(shopSvc)
    itemHandler := item.NewHandler(itemSvc)
    offerHandler := offer.NewHandler(offerSvc)
    orderHandler := order.NewHandler(orderSvc)
    paymentHandler := payment.NewHandler(paymentSvc)
    userHandler := user.NewHandler(userSvc)

	// --- Router ---
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
    
    // CORS
    r.Use(cors.Handler(cors.Options{
        AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"},
        AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
        ExposedHeaders:   []string{"Link"},
        AllowCredentials: true,
        MaxAge:           300,
    }))

    // User Routes (Public)
    r.Post("/register", userHandler.Register)
    r.Post("/login", userHandler.Login)
    
    // User Routes (Protected)
    r.Group(func(r chi.Router) {
        r.Use(user.AuthMiddleware(jwtSecret))
        r.Get("/profile", userHandler.GetProfile)
        r.Put("/profile", userHandler.UpdateProfile)
        r.Post("/change-password", userHandler.ChangePassword)
    })

    // Cart Routes
	r.Post("/carts", cartHandler.CreateCart)
	r.Get("/carts/{cart_id}", cartHandler.GetCart)
	r.Post("/carts/{cart_id}/items", cartHandler.AddItem)
	r.Delete("/carts/{cart_id}/items/{item_id}", cartHandler.RemoveItem)
    
	// Shop Routes
	r.Post("/shops", shopHandler.CreateShop)
	r.Get("/shops/{id}", shopHandler.GetShop)
    r.Get("/shops", shopHandler.ListShops)

	// Item Routes
	r.Post("/items", itemHandler.CreateItem)
	r.Get("/items/{id}", itemHandler.GetItem)
    r.Get("/items", itemHandler.ListItems) // ?shop_id=...
    
    // Offer Routes
    r.Post("/offers", offerHandler.CreateOffer)
    r.Post("/offers/validate", offerHandler.Validate)
    
    // Order Routes
    r.Post("/checkout", orderHandler.Checkout)
    
    // Payment Routes (Mock)
    r.Post("/payments", paymentHandler.ProcessPayment)

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func initSchema(db *sql.DB, repos ...interface{}) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    for _, repo := range repos {
        if r, ok := repo.(interface{ InitSchema(context.Context) error }); ok {
            if err := r.InitSchema(ctx); err != nil {
                 log.Printf("Failed to init schema for repo: %v", err)
            }
        }
    }
}
