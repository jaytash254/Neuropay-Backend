package main

import (
	"fmt"
	"log"
	"net/http"

	"paybill-system/config"
	"paybill-system/database"
	"paybill-system/handlers"
	"paybill-system/services"
)

func main() {
	log.Println("Starting Paybill System...")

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

	// Initialize services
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

	// Setup routes
	mux := http.NewServeMux()
	
	// Health check
	mux.HandleFunc("/health", handler.HealthCheck)
	
	// Paybill callbacks
	mux.HandleFunc("/callback", handler.PaybillCallback)
	mux.HandleFunc("/b2c/timeout", handler.B2CTimeout)
	mux.HandleFunc("/b2c/result", handler.B2CResult)
	
	// API endpoints
	mux.HandleFunc("/api/withdraw", handler.ProcessWithdrawal)
	mux.HandleFunc("/api/balance", handler.GetBalance)
	mux.HandleFunc("/api/transactions", handler.GetTransactions)
	
	// Admin endpoints
	mux.HandleFunc("/admin/transactions", handler.GetAllTransactions)
	mux.HandleFunc("/admin/customers", handler.GetAllCustomers)
	mux.HandleFunc("/admin/stats", handler.GetTransactionStats)
	
	// Test endpoints (for development)
	mux.HandleFunc("/api/test/deposit", handler.CreateTestDeposit)

	// Add logging and CORS middleware
	corsMux := corsMiddleware(mux)
	loggedMux := loggingMiddleware(corsMux)

	// Start server
	serverAddr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Server starting on %s", serverAddr)
	log.Println("Available endpoints:")
	log.Println("  GET  /health - Health check")
	log.Println("  POST /callback - Paybill deposit callback")
	log.Println("  POST /api/withdraw - Process withdrawal")
	log.Println("  GET  /api/balance?phone_number=254... - Get customer balance")
	log.Println("  GET  /api/transactions?phone_number=254... - Get transaction history")
	log.Println("  POST /api/test/deposit - Create test deposit (development only)")

	if err := http.ListenAndServe(serverAddr, loggedMux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// corsMiddleware handles CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
	
		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
	
		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs all HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}
