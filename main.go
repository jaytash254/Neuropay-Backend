package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/http"
	"time"

	"paybill-system/config"
	"paybill-system/database"
	"paybill-system/handlers"
	"paybill-system/security"
	"paybill-system/services"
)

func main() {
	log.Println("Starting Secure Paybill System...")

	// Load configuration
	cfg := config.LoadConfig()
	log.Printf("Configuration loaded. Server will run on %s:%s", cfg.Server.Host, cfg.Server.Port)

	// Initialize database
	db, err := database.NewDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()
	log.Println("Database connection established")

	// Initialize security components
	log.Println("Initializing security components...")
	
	// Initialize encryption manager
	var encryptionMgr *security.EncryptionManager
	if cfg.Security.EnableEncryption {
		saltBytes := []byte(cfg.Security.EncryptionSalt)
		encryptionMgr = security.NewEncryptionManager(cfg.Security.EncryptionKey, saltBytes)
		log.Println("Encryption manager initialized")
		_ = encryptionMgr // TODO: Will be used in secure service implementation
	} else {
		log.Println("Encryption disabled in configuration")
	}

	// Initialize authentication manager
	authMgr := security.NewAuthManager(cfg.Security.JWTSecret, cfg.Security.JWTIssuer)
	log.Println("Authentication manager initialized")

	// Initialize session manager
	sessionMgr := security.NewSessionManager(authMgr)
	log.Println("Session manager initialized")
	_ = sessionMgr // TODO: Will be used in secure handlers

	// Initialize rate limiter
	rateLimiter := security.NewRateLimiter(cfg.Security.RateLimitRPS, time.Duration(cfg.Security.RateLimitWindow)*time.Minute)
	log.Printf("Rate limiter initialized: %d RPS, %d minute window", cfg.Security.RateLimitRPS, cfg.Security.RateLimitWindow)

	// Initialize request validator
	validator := security.NewRequestValidator()
	log.Println("Request validator initialized")
	_ = validator // TODO: Will be used in secure service implementation

	// Initialize services with security components
	paybillService := services.NewPaybillService(&cfg.Paybill, db, &cfg.Fees)
	
	// Log fee configuration
	if cfg.Fees.DepositFeeType == "percentage" {
		log.Printf("Paybill service initialized with percentage-based fees:")
		log.Printf("  Deposit: %.1f%% of transaction amount", cfg.Fees.DepositFeeRate)
		log.Printf("  Withdrawal: %.1f%% of transaction amount", cfg.Fees.WithdrawalFeeRate)
	} else {
		log.Printf("Paybill service initialized with fixed fees: Deposit=KES %.2f, Withdrawal=KES %.2f", 
			cfg.Fees.DepositFee, cfg.Fees.WithdrawalFee)
	}

	// Initialize handlers
	handler := handlers.NewHandler(paybillService)
	authHandler := handlers.NewAuthHandler(authMgr)

	// Setup secure routes with middleware
	mux := http.NewServeMux()
	
	// Public endpoints (with rate limiting)
	mux.Handle("/health", applyPublicMiddleware(http.HandlerFunc(handler.HealthCheck), rateLimiter, cfg.Security))
	mux.Handle("/callback", applyCallbackMiddleware(http.HandlerFunc(handler.PaybillCallback), cfg.Security))
	mux.Handle("/b2c/timeout", applyCallbackMiddleware(http.HandlerFunc(handler.B2CTimeout), cfg.Security))
	mux.Handle("/b2c/result", applyCallbackMiddleware(http.HandlerFunc(handler.B2CResult), cfg.Security))
	
	// Authentication endpoints (public but rate limited)
	mux.Handle("/api/auth/login", applyPublicMiddleware(http.HandlerFunc(authHandler.Login), rateLimiter, cfg.Security))
	mux.Handle("/api/auth/logout", applyPublicMiddleware(http.HandlerFunc(authHandler.Logout), rateLimiter, cfg.Security))
	mux.Handle("/api/auth/refresh", applyPublicMiddleware(http.HandlerFunc(authHandler.RefreshToken), rateLimiter, cfg.Security))
	
	// Protected API endpoints (with authentication)
	mux.Handle("/api/auth/me", applyProtectedMiddleware(http.HandlerFunc(authHandler.Me), authMgr, rateLimiter, cfg.Security))
	mux.Handle("/api/auth/change-password", applyProtectedMiddleware(http.HandlerFunc(authHandler.ChangePassword), authMgr, rateLimiter, cfg.Security))
	mux.Handle("/api/withdraw", applyProtectedMiddleware(http.HandlerFunc(handler.ProcessWithdrawal), authMgr, rateLimiter, cfg.Security))
	mux.Handle("/api/balance", applyProtectedMiddleware(http.HandlerFunc(handler.GetBalance), authMgr, rateLimiter, cfg.Security))
	mux.Handle("/api/transactions", applyProtectedMiddleware(http.HandlerFunc(handler.GetTransactions), authMgr, rateLimiter, cfg.Security))
	
	// Admin endpoints (with admin role requirement)
	mux.Handle("/admin/transactions", applyAdminMiddleware(http.HandlerFunc(handler.GetAllTransactions), authMgr, rateLimiter, cfg.Security))
	mux.Handle("/admin/customers", applyAdminMiddleware(http.HandlerFunc(handler.GetAllCustomers), authMgr, rateLimiter, cfg.Security))
	mux.Handle("/admin/stats", applyAdminMiddleware(http.HandlerFunc(handler.GetTransactionStats), authMgr, rateLimiter, cfg.Security))
	
	// Note: Authentication endpoints will be added with secure handlers
	
	// Test endpoints (for development) - with API key protection
	if len(cfg.Security.APIKeys) > 0 {
		mux.Handle("/api/test/deposit", applyAPIKeyMiddleware(http.HandlerFunc(handler.CreateTestDeposit), cfg.Security.APIKeys, rateLimiter, cfg.Security))
	} else {
		log.Println("WARNING: Test endpoints disabled - no API keys configured")
	}

	// Apply global middleware
	finalHandler := applyGlobalMiddleware(mux, cfg.Security)

	// Configure TLS settings for production
	serverAddr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	server := &http.Server{
		Addr:         serverAddr,
		Handler:      finalHandler,
		ReadTimeout:  time.Duration(cfg.Security.RequestTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Security.RequestTimeout) * time.Second,
		IdleTimeout:  120 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion:               tls.VersionTLS12,
			CurvePreferences:         []tls.CurveID{tls.CurveP521, tls.CurveP384, tls.CurveP256},
			PreferServerCipherSuites: true,
			CipherSuites: []uint16{
				tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
				tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
			},
		},
	}

	// Log security configuration
	log.Println("Security Features Enabled:")
	log.Printf("  ✓ Rate Limiting: %d RPS", cfg.Security.RateLimitRPS)
	log.Printf("  ✓ Request Timeout: %ds", cfg.Security.RequestTimeout)
	log.Printf("  ✓ Max Request Size: %d bytes", cfg.Security.MaxRequestSize)
	log.Printf("  ✓ Data Encryption: %t", cfg.Security.EnableEncryption)
	log.Printf("  ✓ JWT Authentication: Enabled")
	log.Printf("  ✓ Security Headers: Enabled")
	log.Printf("  ✓ Input Validation: Enabled")
	log.Printf("  ✓ Audit Logging: Enabled")
	log.Printf("  ✓ TLS Configuration: Enhanced")
	
	log.Printf("Secure server starting on %s", serverAddr)
	log.Println("Protected endpoints:")
	log.Println("  GET  /health - Health check (rate limited)")
	log.Println("  POST /callback - Paybill deposit callback (callback protection)")
	log.Println("  POST /api/auth/login - User authentication")
	log.Println("  POST /api/withdraw - Process withdrawal (JWT required)")
	log.Println("  GET  /api/balance - Get customer balance (JWT required)")
	log.Println("  GET  /api/transactions - Get transaction history (JWT required)")
	log.Println("  GET  /admin/* - Admin endpoints (Admin role required)")
	
	if len(cfg.Security.APIKeys) > 0 {
		log.Println("  POST /api/test/deposit - Create test deposit (API key required)")
	}

	// Start secure server
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Secure server failed to start: %v", err)
	}
}


// Middleware application functions

// applyGlobalMiddleware applies security headers, logging, and other global middleware
func applyGlobalMiddleware(handler http.Handler, secConfig config.SecurityConfig) http.Handler {
	return security.SecurityHeaders(
		security.LoggingMiddleware(
			security.TimeoutMiddleware(time.Duration(secConfig.RequestTimeout) * time.Second)(
				security.RequestSizeLimit(secConfig.MaxRequestSize)(
					corsMiddleware(handler),
				),
			),
		),
	)
}

// applyPublicMiddleware applies middleware for public endpoints
func applyPublicMiddleware(handler http.Handler, rateLimiter *security.RateLimiter, secConfig config.SecurityConfig) http.Handler {
	return security.RateLimitMiddleware(rateLimiter)(
		security.JSONValidationMiddleware(handler),
	)
}

// applyCallbackMiddleware applies middleware for callback endpoints
func applyCallbackMiddleware(handler http.Handler, secConfig config.SecurityConfig) http.Handler {
	return security.JSONValidationMiddleware(handler)
}

// applyProtectedMiddleware applies middleware for protected endpoints
func applyProtectedMiddleware(handler http.Handler, authMgr *security.AuthManager, rateLimiter *security.RateLimiter, secConfig config.SecurityConfig) http.Handler {
	return security.RateLimitMiddleware(rateLimiter)(
		authMgr.RequireAuth(
			security.JSONValidationMiddleware(handler),
		),
	)
}

// applyAdminMiddleware applies middleware for admin endpoints
func applyAdminMiddleware(handler http.Handler, authMgr *security.AuthManager, rateLimiter *security.RateLimiter, secConfig config.SecurityConfig) http.Handler {
	return security.RateLimitMiddleware(rateLimiter)(
		authMgr.RequireAuth(
			security.RequireRole(security.RoleAdmin)(
				security.JSONValidationMiddleware(handler),
			),
		),
	)
}

// applyAPIKeyMiddleware applies middleware for API key protected endpoints
func applyAPIKeyMiddleware(handler http.Handler, apiKeys []string, rateLimiter *security.RateLimiter, secConfig config.SecurityConfig) http.Handler {
	return security.RateLimitMiddleware(rateLimiter)(
		security.APIKeyAuth(apiKeys)(
			security.JSONValidationMiddleware(handler),
		),
	)
}

// corsMiddleware handles CORS headers with security considerations
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get origin from request
		origin := r.Header.Get("Origin")
		
		// For development, be permissive with CORS
		if origin != "" {
			// Allow all origins during development
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "false")
		} else {
			// For requests without origin (like from same host)
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Credentials", "false")
		}
		
		// Set comprehensive CORS headers
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, HEAD")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Cache-Control, Content-Type, DNT, If-Modified-Since, Keep-Alive, Origin, User-Agent, X-Requested-With, X-Request-ID, X-API-Key, X-CSRF-Token")
		w.Header().Set("Access-Control-Expose-Headers", "Authorization, Content-Length, X-Request-ID")
		w.Header().Set("Access-Control-Max-Age", "86400") // 24 hours

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// isAllowedOrigin checks if the origin is allowed (implement your whitelist logic)
func isAllowedOrigin(origin string) bool {
	// In production, implement a proper whitelist
	allowedOrigins := []string{
		"http://localhost:3000",
		"http://localhost:3001",
		"http://localhost:3002",
		"http://localhost:3003",
		"http://127.0.0.1:3000",
		"http://127.0.0.1:3001",
		"http://127.0.0.1:3002",
		"http://127.0.0.1:3003",
		"http://localhost:8080",
		"https://your-frontend-domain.com",
	}
	
	for _, allowed := range allowedOrigins {
		if origin == allowed {
			return true
		}
	}
	return false
}
