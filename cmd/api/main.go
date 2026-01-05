package main

import (
	"agritech-backend/internal/config"
	"agritech-backend/internal/handler"
	"agritech-backend/internal/middleware"
	"agritech-backend/internal/migration"
	"agritech-backend/internal/seeder"
	"agritech-backend/pkg/utils"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Run migrations
	if err := migration.AutoMigrate(cfg.DB); err != nil {
		log.Fatal("Migration failed:", err)
	}

	// Seed initial data
	if err := seeder.SeedVehicleTypes(cfg.DB); err != nil {
		log.Fatal("Seeding failed:", err)
	}

	// Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Agritech Backend API",
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New())

	// Create notification enqueuer for async notifications
	notifier := utils.NewNotificationEnqueuer("localhost:6379")

	// Health check
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"message": "Agritech Backend API is running!",
			"version": "1.0.0",
		})
	})

	app.Get("/health", func(c *fiber.Ctx) error {
		// Check DB connection
		sqlDB, err := cfg.DB.DB()
		dbStatus := "connected"
		if err != nil || sqlDB.Ping() != nil {
			dbStatus = "disconnected"
		}
		return c.JSON(fiber.Map{
			"status":   "healthy",
			"database": dbStatus,
		})
	})

	// API Routes
	api := app.Group("/api/v1")
	
	// Auth (public)
	authHandler := handler.NewAuthHandler(cfg.DB)
	api.Post("/register", authHandler.Register)
	api.Post("/login", authHandler.Login)

	// Shipping (public for estimation)
	shippingHandler := handler.NewShippingHandler(cfg.DB)
	api.Post("/shipping/estimate", shippingHandler.GetShippingEstimate)
	api.Post("/shipping/estimate-by-address", shippingHandler.GetShippingEstimateByAddress)
	api.Post("/shipping/estimate-by-product", shippingHandler.GetShippingEstimateByProduct)

	// Vehicles (public)
	vehicleHandler := handler.NewVehicleHandler(cfg.DB)
	api.Get("/vehicles", vehicleHandler.GetVehicleTypes)

	// Products
	productHandler := handler.NewProductHandler(cfg.DB)
	api.Get("/products", productHandler.GetProducts)                                    // Public
	api.Get("/products/:id", productHandler.GetProduct)                                 // Public
	
	// Protected routes (requires authentication)
	api.Post("/products", middleware.JWTMiddleware(), middleware.RequireRole("petani", "admin"), productHandler.CreateProduct)
	api.Put("/products/:id", middleware.JWTMiddleware(), middleware.RequireRole("petani", "admin"), productHandler.UpdateProduct)
	api.Delete("/products/:id", middleware.JWTMiddleware(), middleware.RequireAdmin(), productHandler.DeleteProduct)

	// Orders (authenticated users only)
	orderHandler := handler.NewOrderHandler(cfg.DB, notifier)
	api.Post("/checkout", middleware.JWTMiddleware(), orderHandler.Checkout)
	api.Get("/orders/:id/status", middleware.JWTMiddleware(), orderHandler.GetOrderStatus)
	api.Post("/orders/:id/confirm-pool", middleware.JWTMiddleware(), orderHandler.ConfirmPool)
	api.Post("/orders/:id/force-confirm-pool", middleware.JWTMiddleware(), orderHandler.ForceConfirmPool) // TESTING ONLY

	// Addresses (authenticated users only)
	addressHandler := handler.NewAddressHandler(cfg.DB)
	api.Get("/addresses", middleware.JWTMiddleware(), addressHandler.GetMyAddresses)
	api.Post("/addresses", middleware.JWTMiddleware(), addressHandler.CreateAddress)
	api.Get("/addresses/:id", middleware.JWTMiddleware(), addressHandler.GetAddress)
	api.Put("/addresses/:id", middleware.JWTMiddleware(), addressHandler.UpdateAddress)
	api.Delete("/addresses/:id", middleware.JWTMiddleware(), addressHandler.DeleteAddress)
	api.Post("/addresses/:id/set-default", middleware.JWTMiddleware(), addressHandler.SetDefaultAddress)

	// Wallet (authenticated users only)
	walletHandler := handler.NewWalletHandler(cfg.DB, notifier)
	api.Get("/wallet", middleware.JWTMiddleware(), walletHandler.GetWalletBalance)
	api.Post("/wallet/topup", middleware.JWTMiddleware(), walletHandler.TopUpWallet)
	api.Get("/wallet/transactions", middleware.JWTMiddleware(), walletHandler.GetTransactionHistory)
	api.Post("/orders/:id/pay", middleware.JWTMiddleware(), walletHandler.PayOrder)

	// Cart (authenticated users only)
	cartHandler := handler.NewCartHandler(cfg.DB)
	api.Get("/cart", middleware.JWTMiddleware(), cartHandler.GetMyCart)
	api.Post("/cart/items", middleware.JWTMiddleware(), cartHandler.AddToCart)
	api.Put("/cart/items/:id", middleware.JWTMiddleware(), cartHandler.UpdateCartItem)
	api.Delete("/cart/items/:id", middleware.JWTMiddleware(), cartHandler.RemoveFromCart)
	api.Delete("/cart", middleware.JWTMiddleware(), cartHandler.ClearCart)

	// Driver Routes (authenticated drivers)
	driverRouteHandler := handler.NewDriverRouteHandler(cfg.DB)
	api.Post("/driver/routes", middleware.JWTMiddleware(), driverRouteHandler.CreateRoute)
	api.Get("/driver/routes", middleware.JWTMiddleware(), driverRouteHandler.GetMyRoutes)
	api.Get("/driver/routes/:id", middleware.JWTMiddleware(), driverRouteHandler.GetRoute)
	api.Get("/driver/routes/:id/available-requests", middleware.JWTMiddleware(), driverRouteHandler.GetAvailableRequests)
	api.Post("/driver/routes/:id/accept-request/:request_id", middleware.JWTMiddleware(), driverRouteHandler.AcceptRequest)
	api.Put("/driver/routes/:id", middleware.JWTMiddleware(), driverRouteHandler.UpdateRoute)
	api.Delete("/driver/routes/:id", middleware.JWTMiddleware(), driverRouteHandler.DeleteRoute)

	// Shipping Requests (authenticated buyers)
	shippingRequestHandler := handler.NewShippingRequestHandler(cfg.DB)
	api.Post("/shipping-requests", middleware.JWTMiddleware(), shippingRequestHandler.CreateRequest)
	api.Get("/shipping-requests", middleware.JWTMiddleware(), shippingRequestHandler.GetMyRequests)
	api.Get("/shipping-requests/:id", middleware.JWTMiddleware(), shippingRequestHandler.GetRequest)
	api.Get("/shipping-requests/:id/available-routes", middleware.JWTMiddleware(), shippingRequestHandler.GetAvailableRoutes)
	api.Post("/shipping-requests/:id/accept-route/:route_id", middleware.JWTMiddleware(), shippingRequestHandler.AcceptRoute)
	api.Put("/shipping-requests/:id", middleware.JWTMiddleware(), shippingRequestHandler.UpdateRequest)
	api.Delete("/shipping-requests/:id", middleware.JWTMiddleware(), shippingRequestHandler.DeleteRequest)

	// Start server
	log.Println("🚀 Server starting on :3000")
	log.Println("📝 Role-based authorization enabled")
	log.Println("⚠️  Testing endpoint available: /orders/:id/force-confirm-pool")
	if err := app.Listen(":3000"); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
