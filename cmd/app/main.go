package main

import (
	"finance-manager/config"
	"finance-manager/database"
	"finance-manager/handlers"
	"finance-manager/middleware"
	"finance-manager/services"
	"finance-manager/services/gtip"
	"fmt"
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
	cfg := config.LoadConfig()

	// Initialize logger service
	var loggerService *services.LoggerService
	var appLogger *services.ApplicationLogger
	if cfg.EnableLogging {
		loggerService = services.NewLoggerService(cfg.LoggerEndpoint, cfg.LoggerServiceName)
		appLogger = services.NewApplicationLogger(loggerService)
		log.Printf("✅ External logging enabled - endpoint: %s", cfg.LoggerEndpoint)

		// Log application startup
		appLogger.LogSystemEvent("startup", "Finance Manager application starting up")
	} else {
		log.Println("⚠️  External logging is DISABLED")
	}

	// Setup database connection
	db, err := database.SetupDatabase(cfg)
	if err != nil {
		if appLogger != nil {
			appLogger.LogCriticalError("database.connection_failed", "Failed to connect to database", err)
		}
		log.Fatalf("Failed to connect to database: %v", err)
	}
	if appLogger != nil {
		appLogger.LogDatabaseEvent("connection_established", "Successfully connected to database", nil)
	}

	// Run all migrations
	if err := database.RunAllMigrations(db); err != nil {
		if appLogger != nil {
			appLogger.LogCriticalError("database.migration_failed", "Failed to migrate database", err)
		}
		log.Fatalf("Failed to migrate database: %v", err)
	}
	if appLogger != nil {
		appLogger.LogDatabaseEvent("migration_completed", "Database migrations completed successfully", nil)
	} // Initialize services
	erpNextService := services.NewERPNextService(cfg)
	erpNextProxyService := services.NewERPNextProxyService()
	userInfoService := services.NewUserInfoService(db)

	// Initialize FCM service
	fcmService, err := services.NewFCMService(db, cfg.FirebaseServiceAccountPath, cfg.FirebaseProjectID)
	if err != nil {
		log.Printf("Warning: Failed to initialize FCM service: %v", err)
	}

	// Initialize GTIP Payment client
	log.Printf("GTIP Configuration - BaseURL: %s, SecurityKey: %s, TenantMappings: %d",
		cfg.GtipBaseURL, cfg.GtipSecurityKey, len(cfg.GtipTenantMap))
	gtipClient := gtip.NewClient(cfg.GtipBaseURL, cfg.GtipSecurityKey)
	paymentService := services.NewPaymentService(db, gtipClient, cfg)

	notificationService := services.NewNotificationService(db, userInfoService, fcmService)
	transactionService := services.NewTransactionService(db, erpNextService, userInfoService, notificationService, nil)

	// Initialize ERPNext proxy handler with transaction service dependency
	erpNextProxyHandler := handlers.NewERPNextProxyHandler(erpNextProxyService, transactionService)
	quotaService := services.NewQuotaService(db)
	userService := services.NewUserService(db)
	fileService := services.NewFileService(os.Getenv("UPLOAD_DIR"), os.Getenv("API_URL_OPEN_FILE"), os.Getenv("OCR_API_KEY"), transactionService)
	reportService := services.NewReportService(db, erpNextService)

	// Initialize default quota values (controlled by environment variable)
	if os.Getenv("ENABLE_QUOTA_AUTO_INIT") == "true" {
		quotaInitializer := services.NewQuotaDefaultInitializer(db)
		if err := quotaInitializer.InitializeDefaultQuotas(); err != nil {
			log.Printf("Warning: failed to initialize default quotas: %v", err)
		}

		// Initialize default quota package templates
		if err := quotaService.InitializeDefaultQuotaPackageTemplates(); err != nil {
			log.Printf("Warning: failed to initialize default quota package templates: %v", err)
		}
		log.Println("✅ Quota auto-initialization is ENABLED")
	} else {
		log.Println("⚠️  Quota auto-initialization is DISABLED (set ENABLE_QUOTA_AUTO_INIT=true to enable)")
	}

	// Initialize auth controller from the existing GTIP auth
	authExchangeService := services.NewAuthExchangeService()
	authExchangeHandler := handlers.NewAuthExchangeHandler(authExchangeService)
	// authHandler := handlers.NewAuthHandler(services.NewAuthService())
	authCtrl := middleware.NewAuthMiddleware(db)

	// Initialize handlers
	companyService := services.NewCompanyService(db, erpNextService)
	fcmHandler := handlers.NewFCMHandler(fcmService)
	notificationHandler := handlers.NewNotificationHandler(notificationService)
	transactionHandler := handlers.NewTransactionHandler(transactionService, quotaService, companyService)
	userHandler := handlers.NewUserHandler(userService, companyService)
	reportHandler := handlers.NewReportHandler(erpNextService, reportService, transactionService)
	quotaHandler := handlers.NewQuotaHandler(quotaService)
	fileHandler := handlers.NewFileHandler(fileService, transactionService)
	healthHandler := handlers.NewHealthHandler(erpNextService) // Health check handler with ERPNext service
	clientItemHandler := handlers.NewClientItemHandler(services.NewClientItemService(db))

	// Initialize BOM service and handler
	bomService := services.NewBOMService(db, erpNextService)
	bomHandler := handlers.NewBOMHandler(erpNextService, transactionService, bomService) // BOM handler for manufacturing companies

	// Initialize Work Order service and handler (simple version)
	workOrderService := services.NewWorkOrderService(db, erpNextService, reportService)
	workOrderHandler := handlers.NewWorkOrderHandler(workOrderService)

	companyHandler := handlers.NewCompanyHandler(db, companyService, transactionService)
	cleanupHandler := handlers.NewCleanupHandler(db)                                // Cleanup handler for data management
	paymentHandler := handlers.NewPaymentHandler(paymentService, quotaService, cfg) // Payment handler with quota service
	// itemMigrationHandler := handlers.NewItemMigrationHandler(db, erpNextProxyService) // Item migration handler for populating empty item names

	// Initialize asset service and handler
	assetService := services.NewAssetService(erpNextProxyService)
	assetHandler := handlers.NewAssetHandler(assetService, transactionService)

	// Initialize stock reconciliation service and handler
	stockReconciliationService := services.NewStockReconciliationService(db, erpNextService, erpNextProxyService, reportService)
	stockReconciliationHandler := handlers.NewStockReconciliationHandler(stockReconciliationService)

	// Initialize transaction note service and handler
	transactionNoteService := services.NewTransactionNoteService(db)
	transactionNoteHandler := handlers.NewTransactionNoteHandler(transactionNoteService, transactionService, userInfoService)

	// Initialize router
	router := gin.Default()
	// Setup CORS and other middleware
	router.Use(gin.Recovery())
	router.Use(middleware.CORSMiddleware())       // Add CORS support
	router.Use(middleware.GTIPClientMiddleware()) // Add GTIP-Client-Id middleware
	router.Use(middleware.RequestLogger())        // Tambahkan global request logger

	// Add HTTP logger middleware if external logging is enabled
	if loggerService != nil {
		router.Use(middleware.HTTPLoggerMiddleware(loggerService))
		log.Println("✅ HTTP logging middleware enabled")
	}

	// Health check endpoint (public)
	router.GET("/health", middleware.APIAccessLogger("GET /health"), healthHandler.TestConnection)

	// Asset routes (alternative access without /api prefix - requires authentication)
	assetRoutes := router.Group("/assets")
	assetRoutes.Use(authCtrl.GtipProtectedHandler)
	{
		assetRoutes.GET("", middleware.APIAccessLogger("GET /assets"), assetHandler.GetAssets)
		assetRoutes.GET("/:assetName", middleware.APIAccessLogger("GET /assets/:assetName"), assetHandler.GetAssetDetail)
		assetRoutes.GET("/company/:company", middleware.APIAccessLogger("GET /assets/company/:company"), assetHandler.GetAssetsByCompany)
		assetRoutes.GET("/search", middleware.APIAccessLogger("GET /assets/search"), assetHandler.SearchAssets)
		assetRoutes.GET("/summaries", middleware.APIAccessLogger("GET /assets/summaries"), assetHandler.GetAssetSummaries)
	}

	// API routes
	api := router.Group("/api")
	{
		// Public routes
		api.POST("/login", userHandler.Login)
		api.GET("/health", middleware.APIAccessLogger("GET /api/health"), healthHandler.TestConnection)

		// ERPNext health check routes
		api.GET("/health/erpnext", middleware.APIAccessLogger("GET /api/health/erpnext"), healthHandler.TestERPNextConnection)
		api.GET("/health/erpnext/doctypes", middleware.APIAccessLogger("GET /api/health/erpnext/doctypes"), healthHandler.TestERPNextDocTypes)
		api.GET("/health/erpnext/docfields", middleware.APIAccessLogger("GET /api/health/erpnext/docfields"), healthHandler.TestERPNextDocumentFields)
		api.GET("/health/erpnext/create", middleware.APIAccessLogger("GET /api/health/erpnext/create"), healthHandler.TestERPNextCreateDocument)
		api.POST("/health/erpnext/document/submit", middleware.APIAccessLogger("POST /api/health/erpnext/document/submit"), healthHandler.TestSubmitDocument)
		api.POST("/health/erpnext/document/workflow-submit", middleware.APIAccessLogger("POST /api/health/erpnext/document/workflow-submit"), healthHandler.TestWorkflowSubmitDocument)

		// Debug routes (no authentication required)
		api.GET("/test-pl", middleware.APIAccessLogger("GET /api/test-pl"), reportHandler.TestPL)
		api.GET("/test-companies", middleware.APIAccessLogger("GET /api/test-companies"), reportHandler.ListERPNextCompanies)
		api.GET("/test-reports", middleware.APIAccessLogger("GET /api/test-reports"), reportHandler.ListERPNextReports)
		api.GET("/test-accounts", middleware.APIAccessLogger("GET /api/test-accounts"), reportHandler.TestAccountStructure)
		api.GET("/test-transactions", middleware.APIAccessLogger("GET /api/test-transactions"), reportHandler.TestTransactionData)
		api.GET("/test-gl", middleware.APIAccessLogger("GET /api/test-gl"), reportHandler.TestGeneralLedger)
		api.GET("/test-constructed-pl", middleware.APIAccessLogger("GET /api/test-constructed-pl"), reportHandler.TestConstructedPL)

		// ERPNext proxy routes (moved to protected section)

		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/refresh", middleware.APIAccessLogger("POST /api/auth/refresh"), userHandler.RefreshToken)
			auth.POST("/exchange", authExchangeHandler.ExchangeToken)
		}

		// File routes (for static file serving)
		api.Static("/uploads", os.Getenv("UPLOAD_DIR"))
		// Protected routes
		protected := api.Group("")
		protected.Use(authCtrl.GtipProtectedHandler) // User routes

		// Tasks Summary
		taskRoutes := protected.Group("/tasks")
		{
			taskRoutes.GET("/summary", middleware.APIAccessLogger("GET /api/tasks/summary"), transactionHandler.GetTasksSummary)
		}

		// ERPNext proxy routes (protected - requires authentication)
		erpNextRoutes := protected.Group("/erpnext")
		{
			erpNextRoutes.GET("/uom", erpNextProxyHandler.GetUOM)
			erpNextRoutes.POST("/uom", middleware.APIAccessLogger("POST /api/erpnext/uom"), erpNextProxyHandler.CreateUOM)
			erpNextRoutes.GET("/items", middleware.APIAccessLogger("GET /api/erpnext/items"), erpNextProxyHandler.GetItems)
			erpNextRoutes.GET("/items-with-company", middleware.APIAccessLogger("GET /api/erpnext/items-with-company"), erpNextProxyHandler.GetItemsWithCompany)
			erpNextRoutes.GET("/item-groups", erpNextProxyHandler.GetItemGroups)
			erpNextRoutes.GET("/companies", middleware.APIAccessLogger("GET /api/erpnext/companies"), erpNextProxyHandler.GetCompanies)
			erpNextRoutes.POST("/items", erpNextProxyHandler.CreateItem)
			erpNextRoutes.GET("/items/company/:company_name", middleware.APIAccessLogger("GET /api/erpnext/items/company/:company_name"), erpNextProxyHandler.GetItemsByCompany)
			erpNextRoutes.GET("/items/:item_code", erpNextProxyHandler.GetItemByCode)
			erpNextRoutes.POST("/update-expense-account", handlers.NewExpenseAccountHandler(erpNextService).UpdateDocumentExpenseAccount)

			// Debug endpoints for troubleshooting ERPNext communication
			erpNextRoutes.GET("/debug/company-names", middleware.APIAccessLogger("GET /api/erpnext/debug/company-names"), erpNextProxyHandler.DebugCompanyNames)
			erpNextRoutes.GET("/company/:name", middleware.APIAccessLogger("GET /api/erpnext/company/:name"), erpNextProxyHandler.GetCompanyByName)
		}

		// User routes
		userRoutes := protected.Group("/users")
		{
			userRoutes.GET("/profile", userHandler.GetProfile)
			userRoutes.PUT("/profile", middleware.APIAccessLogger("PUT /api/users/profile"), userHandler.UpdateProfile)
			userRoutes.PUT("/profile-picture", middleware.APIAccessLogger("PUT /api/users/profile-picture"), userHandler.UpdateProfilePicture)
			userRoutes.PUT("/change-password", middleware.APIAccessLogger("PUT /api/users/change-password"), userHandler.ChangePassword)

			// Admin user management routes
			adminUsers := userRoutes.Group("/admin")
			adminUsers.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin, middleware.RoleSuperAdmin))
			{
				adminUsers.GET("/clients", middleware.APIAccessLogger("GET /api/users/admin/clients"), userHandler.GetAllClients)
				adminUsers.GET("/recorders", middleware.APIAccessLogger("GET /api/users/admin/recorders"), userHandler.GetAllRecorders)
				adminUsers.GET("/reviewers", middleware.APIAccessLogger("GET /api/users/admin/reviewers"), userHandler.GetAllReviewers)
				adminUsers.GET("/admins", middleware.APIAccessLogger("GET /api/users/admin/admins"), userHandler.GetAllAdmins)
				adminUsers.GET("", middleware.APIAccessLogger("GET /api/users/admin"), userHandler.GetAllUsers)
				adminUsers.GET("/:id", middleware.APIAccessLogger("GET /api/users/admin/:id"), userHandler.GetUserByID)
			}
		}

		// Company routes (only for clients)
		companyRoutes := protected.Group("/companies")
		companyRoutes.Use(authCtrl.GtipRolesGuard(middleware.RoleClient))
		{
			companyRoutes.POST("", middleware.APIAccessLogger("POST /api/companies"), companyHandler.CreateCompany)
			companyRoutes.GET("", middleware.APIAccessLogger("GET /api/companies"), companyHandler.GetUserCompanies)
			companyRoutes.GET("/current", middleware.APIAccessLogger("GET /api/companies/current"), companyHandler.GetCurrentUserCompany)
			companyRoutes.GET("/erp-next", middleware.APIAccessLogger("GET /api/companies/erp-next"), companyHandler.GetCompanyForERPNext)
			companyRoutes.GET("/all-erp-next", middleware.APIAccessLogger("GET /api/companies/all-erp-next"), companyHandler.GetUserCompaniesERPNext)
			companyRoutes.GET("/:id", middleware.APIAccessLogger("GET /api/companies/:id"), companyHandler.GetCompanyByID)
			companyRoutes.PUT("/:id", middleware.APIAccessLogger("PUT /api/companies/:id"), companyHandler.UpdateCompany)
			companyRoutes.DELETE("/:id", middleware.APIAccessLogger("DELETE /api/companies/:id"), companyHandler.DeleteCompany)
			companyRoutes.POST("/:id/sync-erp", middleware.APIAccessLogger("POST /api/companies/:id/sync-erp"), companyHandler.SyncCompanyWithERPNext)
		}

		// Admin routes for company sync (outside of client routes)
		adminCompanyRoutes := protected.Group("/companies/admin")
		adminCompanyRoutes.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin))
		{
			adminCompanyRoutes.POST("/sync-all", middleware.APIAccessLogger("POST /api/companies/admin/sync-all"), companyHandler.AdminSyncAllCompanies)
			adminCompanyRoutes.POST("/sync/:id", middleware.APIAccessLogger("POST /api/companies/admin/sync/:id"), companyHandler.AdminSyncCompanyByID)
			adminCompanyRoutes.POST("/sync-by-user/:gtipID", middleware.APIAccessLogger("POST /api/companies/admin/sync-by-user/:gtipID"), companyHandler.AdminSyncCompanyByUserGTIPID)
			adminCompanyRoutes.POST("/update-warehouses", middleware.APIAccessLogger("POST /api/companies/admin/update-warehouses"), companyHandler.AdminUpdateWarehousesFromERPNext)
			adminCompanyRoutes.GET("/debug-names", middleware.APIAccessLogger("GET /api/companies/admin/debug-names"), companyHandler.AdminDebugCompanyNames)
		}

		// Asset routes (protected - requires authentication and company access)
		assetRoutes := protected.Group("/assets")
		{
			assetRoutes.GET("", middleware.APIAccessLogger("GET /api/assets"), assetHandler.GetAssets)
			assetRoutes.GET("/:assetName", middleware.APIAccessLogger("GET /api/assets/:assetName"), assetHandler.GetAssetDetail)
			assetRoutes.GET("/company/:company", middleware.APIAccessLogger("GET /api/assets/company/:company"), assetHandler.GetAssetsByCompany)
			assetRoutes.GET("/search", middleware.APIAccessLogger("GET /api/assets/search"), assetHandler.SearchAssets)
			assetRoutes.GET("/summaries", middleware.APIAccessLogger("GET /api/assets/summaries"), assetHandler.GetAssetSummaries)
		}

		// Transaction routes
		txRoutes := protected.Group("/transactions")
		{
			// Common transaction routes accessible by all authenticated users
			txRoutes.GET("", middleware.APIAccessLogger("GET /api/transactions"), transactionHandler.GetUserTransactionsWithNames)
			txRoutes.GET("/:id", middleware.APIAccessLogger("GET /api/transactions/:id"), transactionHandler.GetTransactionWithNames)
			txRoutes.GET("/status", middleware.APIAccessLogger("GET /api/transactions/status"), transactionHandler.GetTransactionStatus)

			// File routes accessible by all authenticated users (with access control in handler)
			txRoutes.GET("/:id/files", fileHandler.ListTransactionFiles) // id adalah transactions ID
			txRoutes.GET("/files/:id", fileHandler.GetDocumentFile)      // id adalah file ID
			txRoutes.GET("/files/:id/download", fileHandler.DownloadDocumentFile)

			// Notes routes accessible by all authenticated users
			txRoutes.GET("/:id/notes", middleware.APIAccessLogger("GET /api/transactions/:id/notes"), transactionNoteHandler.GetTransactionNotes)
			txRoutes.POST("/:id/notes", middleware.APIAccessLogger("POST /api/transactions/:id/notes"), transactionNoteHandler.CreateNote)

			// Client routes
			clientTx := txRoutes.Group("")
			clientTx.Use(authCtrl.GtipRolesGuard(middleware.RoleClient))
			{
				clientTx.POST("", middleware.APIAccessLogger("POST /api/transactions"), transactionHandler.CreateTransaction)

				// Transaction items routes (only for clients who own the transaction)
				clientTx.POST("/:id/client-items", middleware.APIAccessLogger("POST /api/transactions/:id/client-items"), clientItemHandler.AddClientItems)
				clientTx.GET("/:id/client-items", middleware.APIAccessLogger("GET /api/transactions/:id/client-items"), clientItemHandler.GetClientItems)
				clientTx.POST("/:id/items", middleware.APIAccessLogger("POST /api/transactions/:id/items"), transactionHandler.AddTransactionItems)
				clientTx.PUT("/:id/items", middleware.APIAccessLogger("PUT /api/transactions/:id/items"), transactionHandler.UpdateTransactionItems)
				clientTx.DELETE("/:id/items/:itemId", middleware.APIAccessLogger("DELETE /api/transactions/:id/items/:itemId"), transactionHandler.DeleteTransactionItem)

				// File management routes (only for clients who own the transaction)
				clientTx.POST("/:id/files", fileHandler.UploadDocumentFile)
				clientTx.DELETE("/files/:id", fileHandler.DeleteDocumentFile)
				clientTx.POST("/files/:id/process", fileHandler.ProcessDocument)
			}

			// Recorder routes
			recorderTx := txRoutes.Group("/record")
			recorderTx.Use(authCtrl.GtipRolesGuard(middleware.RoleRecorder))
			{
				recorderTx.GET("/assignments", middleware.APIAccessLogger("GET /api/transactions/record/assignments"), transactionHandler.GetRecorderAssignmentsWithNames)
				recorderTx.POST("/:id/request-clarification", middleware.APIAccessLogger("POST /api/transactions/record/:id/request-clarification"), transactionHandler.RequestClarification)
				recorderTx.POST("/:id", transactionHandler.RecordTransaction)
			}

			// Reviewer routes
			reviewerTx := txRoutes.Group("/review")
			reviewerTx.Use(authCtrl.GtipRolesGuard(middleware.RoleReviewer))
			{
				reviewerTx.GET("/assignments", middleware.APIAccessLogger("GET /api/transactions/review/assignments"), transactionHandler.GetReviewerAssignmentsWithNames)
				reviewerTx.PUT("/:id", transactionHandler.ReviewTransaction)
			}

			// Admin routes
			adminTx := txRoutes.Group("/admin")
			adminTx.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin))
			{
				adminTx.POST("/assign", transactionHandler.AssignTransaction)
				adminTx.GET("/all", middleware.APIAccessLogger("GET /api/transactions/admin/all"), transactionHandler.GetAllTransactionsWithNames)
			}
		}

		// System routes (authenticated endpoints)
		systemRoutes := protected.Group("/system")
		{
			systemRoutes.GET("/available-years", middleware.APIAccessLogger("GET /api/system/available-years"), reportHandler.GetAvailableYears)
		}

		// Report routes
		reportRoutes := protected.Group("/reports")
		{
			reportRoutes.GET("/financial", reportHandler.GetFinancialReport)
			reportRoutes.GET("/available-years", middleware.APIAccessLogger("GET /api/reports/available-years"), reportHandler.GetAvailableYears)
			reportRoutes.GET("/status", reportHandler.GetStatusReport)
			reportRoutes.GET("/stock-ledger", middleware.APIAccessLogger("GET /api/reports/stock-ledger"), reportHandler.GetStockLedger)

			// Stock report routes - accessible by admin, recorder, reviewer, and client
			stockReportRoutes := reportRoutes.Group("/stock")
			stockReportRoutes.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin, middleware.RoleRecorder, middleware.RoleReviewer, middleware.RoleClient))
			{
				stockReportRoutes.GET("", middleware.APIAccessLogger("GET /api/reports/stock"), reportHandler.GetStockReport)
				stockReportRoutes.GET("/ledger", middleware.APIAccessLogger("GET /api/reports/stock/ledger"), reportHandler.GetStockLedgerReport)
			}
		}
		// Quota routes
		quotaRoutes := protected.Group("/quota")
		{
			// Client routes - available to all authenticated users
			quotaRoutes.GET("/me", quotaHandler.GetUserOwnQuota)
			quotaRoutes.GET("/packages/available", quotaHandler.GetAvailablePackages)
			quotaRoutes.GET("/packages/history", quotaHandler.GetUserPurchaseHistory)

			// NEW: Payment-integrated quota purchase endpoints
			quotaRoutes.POST("/packages/buy", middleware.APIAccessLogger("POST /api/quota/packages/buy"), paymentHandler.CreateQuotaPayment)
			quotaRoutes.POST("/packages/buy-custom", middleware.APIAccessLogger("POST /api/quota/packages/buy-custom"), paymentHandler.CreateCustomQuotaPayment)
			quotaRoutes.GET("/purchases/:orderId/status", middleware.APIAccessLogger("GET /api/quota/purchases/:orderId/status"), paymentHandler.GetQuotaPurchaseStatus)

			// OLD: Direct quota purchase endpoints (deprecated but kept for backward compatibility)
			quotaRoutes.POST("/packages/purchase", quotaHandler.PurchasePackage)
			quotaRoutes.POST("/packages/purchase-custom", quotaHandler.PurchaseCustomizablePackage)
			quotaRoutes.POST("/custom/purchase", quotaHandler.PurchaseCustomQuota)

			// Admin routes
			adminQuota := quotaRoutes.Group("/admin")
			adminQuota.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin))
			{
				adminQuota.POST("/add", quotaHandler.AddQuota)
				adminQuota.POST("/set-limit", quotaHandler.SetQuotaLimit)
				adminQuota.POST("/check-limit", quotaHandler.CheckQuotaLimit)
				adminQuota.POST("/package", quotaHandler.CreateQuotaPackage) // Deprecated
				adminQuota.GET("/packages", quotaHandler.ListAllQuotaPackages)

				// Template management routes
				adminQuota.POST("/templates", quotaHandler.CreateQuotaPackageTemplate)
				adminQuota.PUT("/templates/:id", quotaHandler.UpdateQuotaPackageTemplate)
				adminQuota.DELETE("/templates/:id", quotaHandler.DeactivateQuotaPackageTemplate)
			}
		} // Admin only route for all package templates (active + inactive)
		quotaAdminRoutes := protected.Group("/quota")
		quotaAdminRoutes.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin))
		{
			quotaAdminRoutes.GET("/packages", quotaHandler.GetAllPackageTemplates)
		}

		// Notification routes
		notificationRoutes := protected.Group("/notifications")
		{
			notificationRoutes.GET("", middleware.APIAccessLogger("GET /api/notifications"), notificationHandler.GetNotifications)
			notificationRoutes.PUT("/:id/mark-read", middleware.APIAccessLogger("PUT /api/notifications/:id/mark-read"), notificationHandler.MarkAsRead)
			notificationRoutes.PUT("/mark-all-read", middleware.APIAccessLogger("PUT /api/notifications/mark-all-read"), notificationHandler.MarkAllAsRead)
			notificationRoutes.GET("/unread-count", middleware.APIAccessLogger("GET /api/notifications/unread-count"), notificationHandler.GetUnreadCount)
		}

		// FCM routes for push notifications
		fcmRoutes := protected.Group("/fcm")
		{
			fcmRoutes.POST("/register", middleware.APIAccessLogger("POST /api/fcm/register"), fcmHandler.RegisterToken)
			fcmRoutes.POST("/unregister", middleware.APIAccessLogger("POST /api/fcm/unregister"), fcmHandler.UnregisterToken)
			fcmRoutes.POST("/test", middleware.APIAccessLogger("POST /api/fcm/test"), fcmHandler.TestPushNotification)
		}

		// Payment routes
		paymentRoutes := protected.Group("/payments")
		{
			// Transaction management routes (protected by authentication)
			paymentRoutes.POST("/transactions", middleware.APIAccessLogger("POST /api/payments/transactions"), paymentHandler.CreatePaymentTransaction)
			paymentRoutes.GET("/transactions", middleware.APIAccessLogger("GET /api/payments/transactions"), paymentHandler.ListPaymentTransactions)
			paymentRoutes.GET("/transactions/:transactionId", middleware.APIAccessLogger("GET /api/payments/transactions/:transactionId"), paymentHandler.GetPaymentTransaction)
			paymentRoutes.GET("/transactions/order/:orderId", middleware.APIAccessLogger("GET /api/payments/transactions/order/:orderId"), paymentHandler.GetPaymentTransactionByOrderId)
			// Manual reconciliation route for updating payment status from GTIP
			paymentRoutes.POST("/reconcile/:orderId", middleware.APIAccessLogger("POST /api/payments/reconcile/:orderId"), paymentHandler.ReconcilePaymentByOrderID)
		}

		// GTIP-PAYMENT compatible endpoint (exact match with external API spec)
		// This endpoint matches the GTIP-PAYMENT API documentation format
		api.GET("/transactions/services-get-transaction/:orderId", middleware.APIAccessLogger("GET /api/transactions/services-get-transaction/:orderId"), paymentHandler.GetTransactionStatusFromGTIP)

		// Payment webhook routes (public - no authentication required)
		api.POST("/payments/webhook/status", middleware.APIAccessLogger("POST /api/payments/webhook/status"), paymentHandler.UpdatePaymentStatus)

		// BOM (Bill of Materials) routes for manufacturing companies
		bomRoutes := protected.Group("/bom")
		{
			// Database-based BOM routes (new implementation)
			// Get all BOMs
			bomRoutes.GET("/", middleware.APIAccessLogger("GET /api/bom"), bomHandler.GetAllBOMs)
			// Get BOM by ID
			bomRoutes.GET("/:id", middleware.APIAccessLogger("GET /api/bom/:id"), bomHandler.GetBOM)
			// Get BOM by finished good item
			bomRoutes.GET("/item", middleware.APIAccessLogger("GET /api/bom/item"), bomHandler.GetBOMByFinishedGood) // ?item=ABC&companyId=1
			// Validate BOM for manufacturing
			bomRoutes.GET("/:id/validate", middleware.APIAccessLogger("GET /api/bom/:id/validate"), bomHandler.ValidateBOMForManufacturing)

			// Company-specific routes (restructured to avoid conflicts)
			companyRoutes := bomRoutes.Group("/company")
			{
				// Legacy ERPNext-only route (by company name)
				companyRoutes.GET("/:companyName", middleware.APIAccessLogger("GET /api/bom/company/:companyName"), bomHandler.GetBOMsByCompany)
				// New database route (by company ID with different path)
				companyRoutes.GET("/id/:companyId", middleware.APIAccessLogger("GET /api/bom/company/id/:companyId"), bomHandler.GetBOMsByCompany) // ?activeOnly=true
			}

			// BOM management routes - restricted to recorders and above
			bomManagement := bomRoutes.Group("")
			bomManagement.Use(authCtrl.GtipRolesGuard(middleware.RoleRecorder))
			{
				// New database-based BOM creation
				bomManagement.POST("/database", middleware.APIAccessLogger("POST /api/bom/database"), bomHandler.CreateBOMWithDatabase)
				// Update BOM
				bomManagement.PUT("/:id", middleware.APIAccessLogger("PUT /api/bom/:id"), bomHandler.UpdateBOM)
				// Delete (soft delete) BOM by ERPNext document name (e.g., BOM-ITEM-RDS-2685-004)
				bomManagement.DELETE("/:id", middleware.APIAccessLogger("DELETE /api/bom/:id"), bomHandler.DeleteBOM)

				// Legacy ERPNext-only routes
				bomManagement.POST("", middleware.APIAccessLogger("POST /api/bom"), bomHandler.CreateBOM)
				bomManagement.POST("/quick-create", middleware.APIAccessLogger("POST /api/bom/quick-create"), bomHandler.QuickCreateBOM)
			}
		}

		// Work Order routes for manufacturing companies (simplified - ERPNext only)
		workOrderRoutes := protected.Group("/work-orders")
		{
			// Get all work orders from ERPNext
			workOrderRoutes.GET("/", middleware.APIAccessLogger("GET /api/work-orders"), workOrderHandler.GetAllWorkOrders)

			// Get work orders by company from ERPNext
			workOrderRoutes.GET("/company/:company", middleware.APIAccessLogger("GET /api/work-orders/company/:company"), workOrderHandler.GetWorkOrdersByCompany)

			// Work order management routes - restricted to recorders and above
			workOrderManagement := workOrderRoutes.Group("")
			workOrderManagement.Use(authCtrl.GtipRolesGuard(middleware.RoleRecorder))
			{
				// Create work order in ERPNext
				workOrderManagement.POST("/", middleware.APIAccessLogger("POST /api/work-orders"), workOrderHandler.CreateWorkOrder)
			}
		}

		// Stock Reconciliation routes
		stockReconciliationRoutes := protected.Group("/stock-reconciliation")
		{
			// Client routes - create and view own requests
			clientRoutes := stockReconciliationRoutes.Group("")
			clientRoutes.Use(authCtrl.GtipRolesGuard(middleware.RoleClient))
			{
				// Create new stock reconciliation request
				clientRoutes.POST("", middleware.APIAccessLogger("POST /api/stock-reconciliation"), stockReconciliationHandler.CreateRequest)
				// Get user's own requests
				clientRoutes.GET("/my-requests", middleware.APIAccessLogger("GET /api/stock-reconciliation/my-requests"), stockReconciliationHandler.GetUserRequests)
			}

			// Get specific request by ID (accessible by clients for their own requests and admins for all)
			stockReconciliationRoutes.GET("/:id", middleware.APIAccessLogger("GET /api/stock-reconciliation/:id"), stockReconciliationHandler.GetRequest)

			// Admin routes - read-only monitoring (no approval actions needed)
			adminRoutes := stockReconciliationRoutes.Group("/admin")
			adminRoutes.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin))
			{
				// Get all requests (read-only monitoring)
				adminRoutes.GET("/all", middleware.APIAccessLogger("GET /api/stock-reconciliation/admin/all"), stockReconciliationHandler.GetAllRequests)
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

		// User ID synchronization debug routes
		userSync := debug.Group("/user-sync")
		userSync.Use(authCtrl.GtipProtectedHandler) // Require authentication
		{
			userSync.GET("/manual", userHandler.ManualSyncUserID)
			userSync.GET("/trigger", userHandler.TriggerProfileSync)
			userSync.GET("/bulk-analysis", userHandler.BulkSyncAllUserIDs)
		}

		// Data cleanup routes (DEVELOPMENT ONLY - VERY DANGEROUS!)
		cleanup := debug.Group("/cleanup")
		cleanup.Use(authCtrl.GtipProtectedHandler)
		cleanup.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin)) // Admin only
		{
			cleanup.GET("/status", cleanupHandler.GetCleanupStatus)
			cleanup.POST("/execute", cleanupHandler.CleanupData)
		}

		// Data migration routes (ADMIN ONLY)
		migration := debug.Group("/migration")
		migration.Use(authCtrl.GtipProtectedHandler)
		migration.Use(authCtrl.GtipRolesGuard(middleware.RoleAdmin)) // Admin only
		{
			// migration.POST("/populate-item-names", middleware.APIAccessLogger("POST /api/debug/migration/populate-item-names"), itemMigrationHandler.PopulateItemNames)
		}
	}

	// Check ERPNext connection on startup
	if connected, err := erpNextService.TestConnection(); err != nil {
		log.Printf("Warning: ERPNext connection failed on startup: %v", err)
		if appLogger != nil {
			appLogger.LogERPNextEvent("connection_test_failed", fmt.Sprintf("ERPNext connection failed: %v", err), nil, false)
		}
	} else if connected {
		log.Println("Successfully connected to ERPNext on startup.")
		if appLogger != nil {
			appLogger.LogERPNextEvent("connection_test_success", "Successfully connected to ERPNext on startup", nil, true)
		}
	} else {
		log.Println("Warning: ERPNext connection check returned false on startup.")
		if appLogger != nil {
			appLogger.LogERPNextEvent("connection_test_false", "ERPNext connection check returned false", nil, false)
		}
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if appLogger != nil {
		appLogger.LogSystemEvent("server_starting", fmt.Sprintf("Server starting on port %s", port))
	}

	if err := router.Run(":" + port); err != nil {
		if appLogger != nil {
			appLogger.LogCriticalError("server.start_failed", "Failed to start server", err)
		}
		log.Fatalf("Failed to start server: %v", err)
	}
}
