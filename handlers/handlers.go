package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"paybill-system/models"
	"paybill-system/services"
)

// Handler holds all HTTP handlers
type Handler struct {
	paybillService *services.PaybillService
}

// NewHandler creates a new Handler
func NewHandler(paybillService *services.PaybillService) *Handler {
	return &Handler{
		paybillService: paybillService,
	}
}

// HealthCheck handles health check requests
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"service": "paybill-system",
	})
}

// PaybillCallback handles Paybill deposit callbacks
func (h *Handler) PaybillCallback(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received Paybill callback: %s %s", r.Method, r.URL.Path)
	
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var callback models.PaybillCallback
	if err := json.NewDecoder(r.Body).Decode(&callback); err != nil {
		log.Printf("Error decoding callback: %v", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	log.Printf("Processing callback: %+v", callback)
	
	// Process the deposit
	if err := h.paybillService.ProcessDeposit(&callback); err != nil {
		log.Printf("Error processing deposit: %v", err)
		http.Error(w, "Failed to process deposit", http.StatusInternalServerError)
		return
	}
	
	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"ResultCode": "0",
		"ResultDesc": "Success",
	})
}

// ProcessWithdrawal handles withdrawal requests
func (h *Handler) ProcessWithdrawal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var request models.WithdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error decoding withdrawal request: %v", err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	// Validate request
	if request.PhoneNumber == "" || request.Amount <= 0 {
		http.Error(w, "Invalid phone number or amount", http.StatusBadRequest)
		return
	}
	
	log.Printf("Processing withdrawal request: %+v", request)
	
	// Process withdrawal
	response, err := h.paybillService.ProcessWithdrawal(&request)
	if err != nil {
		log.Printf("Error processing withdrawal: %v", err)
		http.Error(w, "Failed to process withdrawal", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	if response.Success {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusBadRequest)
	}
	json.NewEncoder(w).Encode(response)
}

// GetBalance handles balance inquiry requests
func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	phoneNumber := r.URL.Query().Get("phone_number")
	if phoneNumber == "" {
		http.Error(w, "Phone number is required", http.StatusBadRequest)
		return
	}
	
	balance, err := h.paybillService.GetCustomerBalance(phoneNumber)
	if err != nil {
		log.Printf("Error getting balance for %s: %v", phoneNumber, err)
		http.Error(w, "Customer not found", http.StatusNotFound)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"phone_number": phoneNumber,
		"balance":      balance,
	})
}

// GetTransactions handles transaction history requests
func (h *Handler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	phoneNumber := r.URL.Query().Get("phone_number")
	if phoneNumber == "" {
		http.Error(w, "Phone number is required", http.StatusBadRequest)
		return
	}
	
	limitStr := r.URL.Query().Get("limit")
	limit := 10 // default limit
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}
	
	transactions, err := h.paybillService.GetCustomerTransactions(phoneNumber, limit)
	if err != nil {
		log.Printf("Error getting transactions for %s: %v", phoneNumber, err)
		http.Error(w, "Customer not found", http.StatusNotFound)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"phone_number": phoneNumber,
		"transactions": transactions,
		"count":        len(transactions),
	})
}

// B2CTimeout handles B2C timeout callbacks
func (h *Handler) B2CTimeout(w http.ResponseWriter, r *http.Request) {
	log.Printf("B2C Timeout callback received: %s", r.URL.Path)
	
	// Log the timeout for monitoring
	body := make([]byte, r.ContentLength)
	r.Body.Read(body)
	log.Printf("B2C Timeout body: %s", string(body))
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// B2CResult handles B2C result callbacks
func (h *Handler) B2CResult(w http.ResponseWriter, r *http.Request) {
	log.Printf("B2C Result callback received: %s", r.URL.Path)
	
	// Log the result for monitoring
	body := make([]byte, r.ContentLength)
	r.Body.Read(body)
	log.Printf("B2C Result body: %s", string(body))
	
	// In a production system, you would parse this result and update transaction status accordingly
	// For now, we'll just acknowledge receipt
	
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// GetAllTransactions handles admin requests to view all transactions
func (h *Handler) GetAllTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 50 // default limit for admin view
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 1000 {
			limit = parsedLimit
		}
	}

	offsetStr := r.URL.Query().Get("offset")
	offset := 0
	if offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	transactionType := r.URL.Query().Get("type")
	status := r.URL.Query().Get("status")

	transactions, total, err := h.paybillService.GetAllTransactions(limit, offset, transactionType, status)
	if err != nil {
		log.Printf("Error getting all transactions: %v", err)
		http.Error(w, "Failed to retrieve transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"transactions": transactions,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
		"count":        len(transactions),
	})
}

// GetAllCustomers handles admin requests to view all customers
func (h *Handler) GetAllCustomers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 50 // default limit
	if limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 && parsedLimit <= 1000 {
			limit = parsedLimit
		}
	}

	offsetStr := r.URL.Query().Get("offset")
	offset := 0
	if offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	customers, total, err := h.paybillService.GetAllCustomers(limit, offset)
	if err != nil {
		log.Printf("Error getting all customers: %v", err)
		http.Error(w, "Failed to retrieve customers", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"customers": customers,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
		"count":     len(customers),
	})
}

// GetTransactionStats handles admin requests for transaction statistics
func (h *Handler) GetTransactionStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats, err := h.paybillService.GetTransactionStats()
	if err != nil {
		log.Printf("Error getting transaction stats: %v", err)
		http.Error(w, "Failed to retrieve statistics", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(stats)
}

// CreateTestDeposit creates a test deposit (for development/testing purposes)
func (h *Handler) CreateTestDeposit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var testDeposit struct {
		PhoneNumber string  `json:"phone_number"`
		Amount      float64 `json:"amount"`
		FirstName   string  `json:"first_name"`
		LastName    string  `json:"last_name"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&testDeposit); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}
	
	// Create a mock callback for testing
	callback := &models.PaybillCallback{
		TransactionType:   "Pay Bill",
		TransID:           fmt.Sprintf("TEST%d", time.Now().Unix()),
		TransTime:         time.Now().Format("20060102150405"),
		TransAmount:       fmt.Sprintf("%.0f", testDeposit.Amount),
		BusinessShortCode: "174379",
		BillRefNumber:     testDeposit.PhoneNumber,
		MSISDN:            testDeposit.PhoneNumber,
		FirstName:         testDeposit.FirstName,
		MiddleName:        "",
		LastName:          testDeposit.LastName,
	}
	
	if err := h.paybillService.ProcessDeposit(callback); err != nil {
		log.Printf("Error processing test deposit: %v", err)
		http.Error(w, "Failed to process test deposit", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "success",
		"message": "Test deposit processed successfully",
	})
}
