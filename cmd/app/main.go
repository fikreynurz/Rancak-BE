package main

import (
	"finance-manager/config"
	"finance-manager/database"
	"finance-manager/handlers"
	"finance-manager/middleware"
	"finance-manager/services"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Initialize configuration
	cfg := config.LoadConfig() // Setup database connection
	db, err := database.SetupDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run GTIP migration
	if err := database.MigrateToGTIPOnly(db); err != nil {
		log.Fatalf("Failed to migrate database to GTIP-only: %v", err)
	} // Initialize services
	erpNextService := services.NewERPNextService(cfg)
	transactionService := services.NewTransactionService(db, erpNextService)
	quotaService := services.NewQuotaService(db)
	userService := services.NewUserService(db)
	fileService := services.NewFileService(os.Getenv("UPLOAD_DIR"), os.Getenv("API_URL_OPEN_FILE"), os.Getenv("OCR_API_KEY"), transactionService)
	reportService := services.NewReportService(db, erpNextService)

	// Initialize auth controller from the existing GTIP auth
	authCtrl := middleware.NewAuthMiddleware(db) // Initialize handlers
	transactionHandler := handlers.NewTransactionHandler(transactionService, quotaService)
	userHandler := handlers.NewUserHandler(userService)
	reportHandler := handlers.NewReportHandler(erpNextService, reportService)
	quotaHandler := handlers.NewQuotaHandler(quotaService)
	fileHandler := handlers.NewFileHandler(fileService, transactionService)
	healthHandler := handlers.NewHealthHandler() // Health check handler

	// Initialize router
	router := gin.Default()
	// Setup CORS and other middleware
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware()) // Add CORS support
	router.Use(middleware.RequestLogger())  // Tambahkan global request logger

	// Health check endpoint (public)
	router.GET("/health", middleware.APIAccessLogger("GET /health"), healthHandler.TestConnection)

	// API routes
	api := router.Group("/api")
	{
		// Public routes
		api.POST("/login", userHandler.Login)
		api.GET("/health", middleware.APIAccessLogger("GET /api/health"), healthHandler.TestConnection)

		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/refresh", middleware.APIAccessLogger("POST /api/auth/refresh"), userHandler.RefreshToken)
		}

		// File routes (for static file serving)
		api.Static("/uploads", os.Getenv("UPLOAD_DIR"))
		// Protected routes
		protected := api.Group("")
		protected.Use(authCtrl.GtipProtectedHandler) // User routes
		userRoutes := protected.Group("/users")
		{
			userRoutes.GET("/profile", userHandler.GetProfile)
			userRoutes.PUT("/profile", middleware.APIAccessLogger("PUT /api/users/profile"), userHandler.UpdateProfile)
			userRoutes.PUT("/profile-picture", middleware.APIAccessLogger("PUT /api/users/profile-picture"), userHandler.UpdateProfilePicture)
			userRoutes.PUT("/change-password", middleware.APIAccessLogger("PUT /api/users/change-password"), userHandler.ChangePassword)
		}

		// Transaction routes
		txRoutes := protected.Group("/transactions")
		{ // Client routes
			clientTx := txRoutes.Group("")
			clientTx.Use(authCtrl.GtipRolesGuard(middleware.RoleClient))
			{
				clientTx.POST("", middleware.APIAccessLogger("POST /api/transactions"), transactionHandler.CreateTransaction)
				clientTx.GET("", middleware.APIAccessLogger("GET /api/transactions"), transactionHandler.GetUserTransactions)
				clientTx.GET("/:id", middleware.APIAccessLogger("GET /api/transactions/:id"), transactionHandler.GetTransaction)
				clientTx.GET("/status", middleware.APIAccessLogger("GET /api/transactions/status"), transactionHandler.GetTransactionStatus)

				// File routes for transactions
				clientTx.POST("/:id/files", fileHandler.UploadDocumentFile)
				clientTx.GET("/files/:id", fileHandler.GetDocumentFile)
				clientTx.DELETE("/files/:id", fileHandler.DeleteDocumentFile)
				clientTx.POST("/files/:id/process", fileHandler.ProcessDocument)
			}

			// Recorder routes
			recorderTx := txRoutes.Group("/record")
			recorderTx.Use(authCtrl.GtipRolesGuard(middleware.RoleRecorder))
			{
				recorderTx.GET("/assignments", transactionHandler.GetRecorderAssignments)
				recorderTx.POST("/:id", transactionHandler.RecordTransaction)
			}

			// Reviewer routes
			reviewerTx := txRoutes.Group("/review")
			reviewerTx.Use(authCtrl.GtipRolesGuard(middleware.RoleReviewer))
			{
				reviewerTx.GET("/assignments", transactionHandler.GetReviewerAssignments)
				reviewerTx.PUT("/:id", transactionHandler.ReviewTransaction)
			}

			// Admin routes
			adminTx := txRoutes.Group("/admin")
			adminTx.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin))
			{
				adminTx.POST("/assign", transactionHandler.AssignTransaction)
				adminTx.GET("/all", transactionHandler.GetAllTransactions)
			}
		}

		// Report routes
		reportRoutes := protected.Group("/reports")
		{
			reportRoutes.GET("/financial", reportHandler.GetFinancialReport)
			reportRoutes.GET("/status", reportHandler.GetStatusReport)
		}
		// Quota routes
		quotaRoutes := protected.Group("/quota")
		{
			quotaRoutes.GET("", quotaHandler.GetUserQuota)
			quotaRoutes.GET("/history", quotaHandler.GetQuotaHistory)

			// Admin routes
			adminQuota := quotaRoutes.Group("/admin")
			adminQuota.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin))
			{
				adminQuota.POST("/add", quotaHandler.AddQuota)
				adminQuota.GET("/user/:id", quotaHandler.GetUserQuotaByID)
			}
		}
	}
	// Debug routes for development
	if os.Getenv("ENVIRONMENT") == "development" {
		debug := router.Group("/debug")
		debug.GET("/auth", userHandler.DebugAuth)
		debug.GET("/token", userHandler.DebugToken)
		debug.GET("/user", userHandler.DebugGtipUser)
		debug.GET("/secret", userHandler.DebugSecret)
		debug.GET("/roles", userHandler.DebugUserRoles) // Tambahkan ini
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
