package models

import (
	"time"
)

// TransactionType represents the type of transaction
type TransactionType string

const (
	TransactionTypeDeposit    TransactionType = "deposit"
	TransactionTypeWithdrawal TransactionType = "withdrawal"
)

// TransactionStatus represents the status of a transaction
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
)

// Transaction represents a financial transaction
type Transaction struct {
	ID              string            `json:"id" db:"id"`
	CustomerID      string            `json:"customer_id" db:"customer_id"`
	Type            TransactionType   `json:"type" db:"type"`
	Amount          float64           `json:"amount" db:"amount"`
	ServiceFee      float64           `json:"service_fee" db:"service_fee"`
	NetAmount       float64           `json:"net_amount" db:"net_amount"`
	Status          TransactionStatus `json:"status" db:"status"`
	PaybillRef      string            `json:"paybill_ref" db:"paybill_ref"`
	CreatedAt       time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at" db:"updated_at"`
	Description     string            `json:"description" db:"description"`
}

// Customer represents a customer account
type Customer struct {
	ID                  string    `json:"id" db:"id"`
	PhoneNumber         string    `json:"phone_number" db:"phone_number"`
	PhoneNumberEncrypted string    `json:"-" db:"phone_number_encrypted"` // Encrypted phone number
	Name                string    `json:"name" db:"name"`
	NameEncrypted       string    `json:"-" db:"name_encrypted"` // Encrypted name
	Balance             float64   `json:"balance" db:"balance"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
	UpdatedAt           time.Time `json:"updated_at" db:"updated_at"`
}

// PaybillCallback represents the callback data from Paybill API
type PaybillCallback struct {
	TransactionType   string  `json:"TransactionType"`
	TransID           string  `json:"TransID"`
	TransTime         string  `json:"TransTime"`
	TransAmount       string  `json:"TransAmount"`
	BusinessShortCode string  `json:"BusinessShortCode"`
	BillRefNumber     string  `json:"BillRefNumber"`
	InvoiceNumber     string  `json:"InvoiceNumber"`
	OrgAccountBalance string  `json:"OrgAccountBalance"`
	ThirdPartyTransID string  `json:"ThirdPartyTransID"`
	MSISDN            string  `json:"MSISDN"`
	FirstName         string  `json:"FirstName"`
	MiddleName        string  `json:"MiddleName"`
	LastName          string  `json:"LastName"`
}

// WithdrawRequest represents a withdrawal request
type WithdrawRequest struct {
	CustomerID string  `json:"customer_id"`
	Amount     float64 `json:"amount"`
	PhoneNumber string `json:"phone_number"`
}

// WithdrawResponse represents a withdrawal response
type WithdrawResponse struct {
	Success     bool    `json:"success"`
	Message     string  `json:"message"`
	TransactionID string `json:"transaction_id"`
	AmountSent  float64 `json:"amount_sent"`
	ServiceFee  float64 `json:"service_fee"`
	Balance     float64 `json:"balance"`
}

// TransactionStats represents transaction statistics for admin dashboard
type TransactionStats struct {
	TotalTransactions    int64   `json:"total_transactions"`
	TotalDeposits        int64   `json:"total_deposits"`
	TotalWithdrawals     int64   `json:"total_withdrawals"`
	TotalCustomers       int64   `json:"total_customers"`
	TotalDepositAmount   float64 `json:"total_deposit_amount"`
	TotalWithdrawalAmount float64 `json:"total_withdrawal_amount"`
	TotalFeesCollected   float64 `json:"total_fees_collected"`
	PendingTransactions  int64   `json:"pending_transactions"`
	CompletedTransactions int64  `json:"completed_transactions"`
	FailedTransactions   int64   `json:"failed_transactions"`
	TodayTransactions    int64   `json:"today_transactions"`
	TodayRevenue         float64 `json:"today_revenue"`
}

// TransactionWithCustomer represents a transaction with customer details
type TransactionWithCustomer struct {
	Transaction
	CustomerName  string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`
}
