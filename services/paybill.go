package services

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"paybill-system/config"
	"paybill-system/database"
	"paybill-system/models"

	"github.com/google/uuid"
)

// PaybillService handles all Paybill API operations
type PaybillService struct {
	config *config.PaybillConfig
	db     *database.DB
	fees   *config.FeeConfig
}

// NewPaybillService creates a new PaybillService
func NewPaybillService(cfg *config.PaybillConfig, db *database.DB, fees *config.FeeConfig) *PaybillService {
	return &PaybillService{
		config: cfg,
		db:     db,
		fees:   fees,
	}
}

// AccessTokenResponse represents the OAuth response
type AccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   string `json:"expires_in"`
}

// B2CRequest represents a Business to Customer request
type B2CRequest struct {
	InitiatorName      string `json:"InitiatorName"`
	SecurityCredential string `json:"SecurityCredential"`
	CommandID          string `json:"CommandID"`
	Amount             int    `json:"Amount"`
	PartyA             string `json:"PartyA"`
	PartyB             string `json:"PartyB"`
	Remarks            string `json:"Remarks"`
	QueueTimeOutURL    string `json:"QueueTimeOutURL"`
	ResultURL          string `json:"ResultURL"`
	Occasion           string `json:"Occasion"`
}

// B2CResponse represents the B2C API response
type B2CResponse struct {
	ConversationID         string `json:"ConversationID"`
	OriginatorConversationID string `json:"OriginatorConversationID"`
	ResponseCode           string `json:"ResponseCode"`
	ResponseDescription    string `json:"ResponseDescription"`
}

// getAccessToken retrieves OAuth access token
func (ps *PaybillService) getAccessToken() (string, error) {
	url := ps.config.APIBaseURL + "/oauth/v1/generate?grant_type=client_credentials"
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	
	// Create basic auth header
	auth := base64.StdEncoding.EncodeToString([]byte(ps.config.ConsumerKey + ":" + ps.config.ConsumerSecret))
	req.Header.Add("Authorization", "Basic "+auth)
	req.Header.Add("Content-Type", "application/json")
	
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	
	var tokenResp AccessTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", err
	}
	
	return tokenResp.AccessToken, nil
}

// generateSecurityCredential generates security credential for B2C
func (ps *PaybillService) generateSecurityCredential(initiatorPassword string) string {
	// In production, this should use proper RSA encryption with Safaricom's public key
	// For demo purposes, we'll use base64 encoding
	return base64.StdEncoding.EncodeToString([]byte(initiatorPassword))
}

// ProcessDeposit processes a deposit from Paybill callback
func (ps *PaybillService) ProcessDeposit(callback *models.PaybillCallback) error {
	log.Printf("Processing deposit: %+v", callback)
	
	// Parse amount
	amount, err := strconv.ParseFloat(callback.TransAmount, 64)
	if err != nil {
		return fmt.Errorf("invalid amount: %w", err)
	}
	
	// Calculate fees and net amount using the new fee calculation
	serviceFee := ps.fees.CalculateDepositFee(amount)
	netAmount := amount - serviceFee
	
	// Get or create customer
	customer, err := ps.db.GetCustomerByPhone(callback.MSISDN)
	if err != nil {
		return fmt.Errorf("error getting customer: %w", err)
	}
	
	if customer == nil {
		// Create new customer
		customer = &models.Customer{
			ID:          uuid.New().String(),
			PhoneNumber: callback.MSISDN,
			Name:        fmt.Sprintf("%s %s %s", callback.FirstName, callback.MiddleName, callback.LastName),
			Balance:     0,
		}
		
		if err := ps.db.CreateCustomer(customer); err != nil {
			return fmt.Errorf("error creating customer: %w", err)
		}
	}
	
	// Create transaction record
	transaction := &models.Transaction{
		ID:          uuid.New().String(),
		CustomerID:  customer.ID,
		Type:        models.TransactionTypeDeposit,
		Amount:      amount,
		ServiceFee:  serviceFee,
		NetAmount:   netAmount,
		Status:      models.TransactionStatusCompleted,
		PaybillRef:  callback.TransID,
		Description: fmt.Sprintf("Deposit of KES %.2f with service fee KES %.2f", amount, serviceFee),
	}
	
	if err := ps.db.CreateTransaction(transaction); err != nil {
		return fmt.Errorf("error creating transaction: %w", err)
	}
	
	// Update customer balance
	newBalance := customer.Balance + netAmount
	if err := ps.db.UpdateCustomerBalance(customer.ID, newBalance); err != nil {
		return fmt.Errorf("error updating customer balance: %w", err)
	}
	
	log.Printf("Deposit processed successfully. Customer %s balance updated to KES %.2f", 
		customer.PhoneNumber, newBalance)
	
	return nil
}

// ProcessWithdrawal processes a withdrawal request
func (ps *PaybillService) ProcessWithdrawal(request *models.WithdrawRequest) (*models.WithdrawResponse, error) {
	log.Printf("Processing withdrawal: %+v", request)
	
	// Get customer
	customer, err := ps.db.GetCustomerByPhone(request.PhoneNumber)
	if err != nil {
		return nil, fmt.Errorf("error getting customer: %w", err)
	}
	
	if customer == nil {
		return &models.WithdrawResponse{
			Success: false,
			Message: "Customer not found",
		}, nil
	}
	
	// Calculate withdrawal fee and amount to send using the new fee calculation
	withdrawalFee := ps.fees.CalculateWithdrawalFee(request.Amount)
	amountToSend := request.Amount - withdrawalFee
	
	// Check if customer has sufficient balance
	if customer.Balance < request.Amount {
		return &models.WithdrawResponse{
			Success: false,
			Message: fmt.Sprintf("Insufficient balance. Available: KES %.2f, Requested: KES %.2f", 
				customer.Balance, request.Amount),
		}, nil
	}
	
	// Create transaction record
	transactionID := uuid.New().String()
	transaction := &models.Transaction{
		ID:          transactionID,
		CustomerID:  customer.ID,
		Type:        models.TransactionTypeWithdrawal,
		Amount:      request.Amount,
		ServiceFee:  withdrawalFee,
		NetAmount:   amountToSend,
		Status:      models.TransactionStatusPending,
		Description: fmt.Sprintf("Withdrawal of KES %.2f with service fee KES %.2f", request.Amount, withdrawalFee),
	}
	
	if err := ps.db.CreateTransaction(transaction); err != nil {
		return nil, fmt.Errorf("error creating transaction: %w", err)
	}
	
	// Send money via B2C API
	if err := ps.sendB2C(request.PhoneNumber, int(amountToSend), transactionID); err != nil {
		// Update transaction status to failed
		ps.db.UpdateTransactionStatus(transactionID, models.TransactionStatusFailed)
		
		return &models.WithdrawResponse{
			Success: false,
			Message: fmt.Sprintf("Failed to process withdrawal: %s", err.Error()),
		}, nil
	}
	
	// Update customer balance
	newBalance := customer.Balance - request.Amount
	if err := ps.db.UpdateCustomerBalance(customer.ID, newBalance); err != nil {
		return nil, fmt.Errorf("error updating customer balance: %w", err)
	}
	
	// Update transaction status to completed
	if err := ps.db.UpdateTransactionStatus(transactionID, models.TransactionStatusCompleted); err != nil {
		log.Printf("Warning: Could not update transaction status: %v", err)
	}
	
	return &models.WithdrawResponse{
		Success:       true,
		Message:       "Withdrawal processed successfully",
		TransactionID: transactionID,
		AmountSent:    amountToSend,
		ServiceFee:    withdrawalFee,
		Balance:       newBalance,
	}, nil
}

// sendB2C sends money using B2C API
func (ps *PaybillService) sendB2C(phoneNumber string, amount int, transactionID string) error {
	// Get access token
	token, err := ps.getAccessToken()
	if err != nil {
		return fmt.Errorf("failed to get access token: %w", err)
	}
	
	// Prepare B2C request
	b2cRequest := B2CRequest{
		InitiatorName:      "testapi", // This should be configured
		SecurityCredential: ps.generateSecurityCredential("Safaricom999!*!"), // This should be configured
		CommandID:          "BusinessPayment",
		Amount:             amount,
		PartyA:             ps.config.BusinessShortCode,
		PartyB:             phoneNumber,
		Remarks:            fmt.Sprintf("Withdrawal - Transaction %s", transactionID),
		QueueTimeOutURL:    ps.config.CallbackURL + "/b2c/timeout",
		ResultURL:          ps.config.CallbackURL + "/b2c/result",
		Occasion:           "Withdrawal",
	}
	
	jsonData, err := json.Marshal(b2cRequest)
	if err != nil {
		return fmt.Errorf("failed to marshal B2C request: %w", err)
	}
	
	// Make API call
	url := ps.config.APIBaseURL + "/mpesa/b2c/v1/paymentrequest"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create B2C request: %w", err)
	}
	
	req.Header.Add("Authorization", "Bearer "+token)
	req.Header.Add("Content-Type", "application/json")
	
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send B2C request: %w", err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read B2C response: %w", err)
	}
	
	var b2cResp B2CResponse
	if err := json.Unmarshal(body, &b2cResp); err != nil {
		return fmt.Errorf("failed to unmarshal B2C response: %w", err)
	}
	
	if b2cResp.ResponseCode != "0" {
		return fmt.Errorf("B2C request failed: %s", b2cResp.ResponseDescription)
	}
	
	log.Printf("B2C request successful: %+v", b2cResp)
	return nil
}

// GetCustomerBalance retrieves customer balance
func (ps *PaybillService) GetCustomerBalance(phoneNumber string) (float64, error) {
	customer, err := ps.db.GetCustomerByPhone(phoneNumber)
	if err != nil {
		return 0, err
	}
	
	if customer == nil {
		return 0, fmt.Errorf("customer not found")
	}
	
	return customer.Balance, nil
}

// GetCustomerTransactions retrieves customer transaction history
func (ps *PaybillService) GetCustomerTransactions(phoneNumber string, limit int) ([]models.Transaction, error) {
	customer, err := ps.db.GetCustomerByPhone(phoneNumber)
	if err != nil {
		return nil, err
	}
	
	if customer == nil {
		return nil, fmt.Errorf("customer not found")
	}
	
	return ps.db.GetTransactionsByCustomer(customer.ID, limit)
}

// GetAllTransactions retrieves all transactions for admin dashboard
func (ps *PaybillService) GetAllTransactions(limit, offset int, transactionType, status string) ([]models.TransactionWithCustomer, int64, error) {
	return ps.db.GetAllTransactions(limit, offset, transactionType, status)
}

// GetAllCustomers retrieves all customers for admin dashboard
func (ps *PaybillService) GetAllCustomers(limit, offset int) ([]models.Customer, int64, error) {
	return ps.db.GetAllCustomers(limit, offset)
}

// GetTransactionStats retrieves transaction statistics for admin dashboard
func (ps *PaybillService) GetTransactionStats() (*models.TransactionStats, error) {
	return ps.db.GetTransactionStats()
}
