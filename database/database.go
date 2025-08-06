package database

import (
	"database/sql"
	"fmt"
	"strings"

	"paybill-system/config"
	"paybill-system/models"
	"paybill-system/utils"

	_ "github.com/lib/pq"
)

// DB wraps the database connection
type DB struct {
	conn *sql.DB
}

// NewDB creates a new database connection
func NewDB(cfg *config.DatabaseConfig) (*DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)
	
	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{conn: conn}
	
	// Create tables if they don't exist
	if err := db.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return db, nil
}

// createTables creates the necessary tables
func (db *DB) createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS customers (
			id VARCHAR(36) PRIMARY KEY,
			phone_number VARCHAR(15) UNIQUE NOT NULL,
			name VARCHAR(255) NOT NULL,
			balance DECIMAL(10,2) DEFAULT 0.00,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS transactions (
			id VARCHAR(36) PRIMARY KEY,
			customer_id VARCHAR(36) REFERENCES customers(id),
			type VARCHAR(20) NOT NULL,
			amount DECIMAL(10,2) NOT NULL,
			service_fee DECIMAL(10,2) NOT NULL,
			net_amount DECIMAL(10,2) NOT NULL,
			status VARCHAR(20) DEFAULT 'pending',
			paybill_ref VARCHAR(255),
			description TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_customer_id ON transactions(customer_id)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_type ON transactions(type)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_status ON transactions(status)`,
	}

	for _, query := range queries {
		if _, err := db.conn.Exec(query); err != nil {
			return fmt.Errorf("failed to execute query: %s, error: %w", query, err)
		}
	}

	return nil
}

// GetCustomerByPhone retrieves a customer by phone number
func (db *DB) GetCustomerByPhone(phoneNumber string) (*models.Customer, error) {
	query := `SELECT id, phone_number, name, balance, created_at, updated_at 
			  FROM customers WHERE phone_number = $1`
	
	var customer models.Customer
	err := db.conn.QueryRow(query, phoneNumber).Scan(
		&customer.ID, &customer.PhoneNumber, &customer.Name,
		&customer.Balance, &customer.CreatedAt, &customer.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	
	return &customer, err
}

// CreateCustomer creates a new customer
func (db *DB) CreateCustomer(customer *models.Customer) error {
	query := `INSERT INTO customers (id, phone_number, name, balance, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5, $6)`
	
	now := utils.NowEAT()
	customer.CreatedAt = now
	customer.UpdatedAt = now
	
	_, err := db.conn.Exec(query, customer.ID, customer.PhoneNumber, customer.Name,
		customer.Balance, customer.CreatedAt, customer.UpdatedAt)
	
	return err
}

// UpdateCustomerBalance updates a customer's balance
func (db *DB) UpdateCustomerBalance(customerID string, newBalance float64) error {
	query := `UPDATE customers SET balance = $1, updated_at = $2 WHERE id = $3`
	_, err := db.conn.Exec(query, newBalance, utils.NowEAT(), customerID)
	return err
}

// CreateTransaction creates a new transaction
func (db *DB) CreateTransaction(transaction *models.Transaction) error {
	query := `INSERT INTO transactions (id, customer_id, type, amount, service_fee, net_amount, 
			  status, paybill_ref, description, created_at, updated_at)
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	
	now := utils.NowEAT()
	transaction.CreatedAt = now
	transaction.UpdatedAt = now
	
	_, err := db.conn.Exec(query, transaction.ID, transaction.CustomerID, transaction.Type,
		transaction.Amount, transaction.ServiceFee, transaction.NetAmount, transaction.Status,
		transaction.PaybillRef, transaction.Description, transaction.CreatedAt, transaction.UpdatedAt)
	
	return err
}

// UpdateTransactionStatus updates a transaction's status
func (db *DB) UpdateTransactionStatus(transactionID string, status models.TransactionStatus) error {
	query := `UPDATE transactions SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := db.conn.Exec(query, status, utils.NowEAT(), transactionID)
	return err
}

// GetTransactionsByCustomer retrieves all transactions for a customer
func (db *DB) GetTransactionsByCustomer(customerID string, limit int) ([]models.Transaction, error) {
	query := `SELECT id, customer_id, type, amount, service_fee, net_amount, status, 
			  paybill_ref, description, created_at, updated_at
			  FROM transactions WHERE customer_id = $1 
			  ORDER BY created_at DESC LIMIT $2`
	
	rows, err := db.conn.Query(query, customerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		err := rows.Scan(&t.ID, &t.CustomerID, &t.Type, &t.Amount, &t.ServiceFee,
			&t.NetAmount, &t.Status, &t.PaybillRef, &t.Description,
			&t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	
	return transactions, rows.Err()
}

// GetAllTransactions retrieves all transactions with pagination and filtering
func (db *DB) GetAllTransactions(limit, offset int, transactionType, status string) ([]models.TransactionWithCustomer, int64, error) {
	// Build the query with optional filters
	queryConditions := []string{}
	args := []interface{}{}
	argIndex := 1

	if transactionType != "" {
		queryConditions = append(queryConditions, fmt.Sprintf("t.type = $%d", argIndex))
		args = append(args, transactionType)
		argIndex++
	}

	if status != "" {
		queryConditions = append(queryConditions, fmt.Sprintf("t.status = $%d", argIndex))
		args = append(args, status)
		argIndex++
	}

	whereClause := ""
	if len(queryConditions) > 0 {
		whereClause = "WHERE " + strings.Join(queryConditions, " AND ")
	}

	// Count total records
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) 
		FROM transactions t 
		JOIN customers c ON t.customer_id = c.id 
		%s
	`, whereClause)

	var total int64
	err := db.conn.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get transactions with customer details
	query := fmt.Sprintf(`
		SELECT t.id, t.customer_id, t.type, t.amount, t.service_fee, t.net_amount, 
		       t.status, t.paybill_ref, t.description, t.created_at, t.updated_at,
		       c.name, c.phone_number
		FROM transactions t 
		JOIN customers c ON t.customer_id = c.id 
		%s
		ORDER BY t.created_at DESC 
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, limit, offset)

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var transactions []models.TransactionWithCustomer
	for rows.Next() {
		var t models.TransactionWithCustomer
		err := rows.Scan(&t.ID, &t.CustomerID, &t.Type, &t.Amount, &t.ServiceFee,
			&t.NetAmount, &t.Status, &t.PaybillRef, &t.Description,
			&t.CreatedAt, &t.UpdatedAt, &t.CustomerName, &t.CustomerPhone)
		if err != nil {
			return nil, 0, err
		}
		transactions = append(transactions, t)
	}

	return transactions, total, rows.Err()
}

// GetAllCustomers retrieves all customers with pagination
func (db *DB) GetAllCustomers(limit, offset int) ([]models.Customer, int64, error) {
	// Count total customers
	var total int64
	err := db.conn.QueryRow("SELECT COUNT(*) FROM customers").Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get customers with pagination
	query := `SELECT id, phone_number, name, balance, created_at, updated_at 
			  FROM customers 
			  ORDER BY created_at DESC 
			  LIMIT $1 OFFSET $2`

	rows, err := db.conn.Query(query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var customers []models.Customer
	for rows.Next() {
		var c models.Customer
		err := rows.Scan(&c.ID, &c.PhoneNumber, &c.Name, &c.Balance, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		customers = append(customers, c)
	}

	return customers, total, rows.Err()
}

// GetTransactionStats retrieves transaction statistics
func (db *DB) GetTransactionStats() (*models.TransactionStats, error) {
	stats := &models.TransactionStats{}

	// Get basic counts and amounts
	query := `
		SELECT 
			COUNT(*) as total_transactions,
			SUM(CASE WHEN type = 'deposit' THEN 1 ELSE 0 END) as total_deposits,
			SUM(CASE WHEN type = 'withdrawal' THEN 1 ELSE 0 END) as total_withdrawals,
			SUM(CASE WHEN type = 'deposit' THEN amount ELSE 0 END) as total_deposit_amount,
			SUM(CASE WHEN type = 'withdrawal' THEN amount ELSE 0 END) as total_withdrawal_amount,
			SUM(service_fee) as total_fees_collected,
			SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END) as pending_transactions,
			SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END) as completed_transactions,
			SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END) as failed_transactions
		FROM transactions
	`

	err := db.conn.QueryRow(query).Scan(
		&stats.TotalTransactions, &stats.TotalDeposits, &stats.TotalWithdrawals,
		&stats.TotalDepositAmount, &stats.TotalWithdrawalAmount, &stats.TotalFeesCollected,
		&stats.PendingTransactions, &stats.CompletedTransactions, &stats.FailedTransactions,
	)
	if err != nil {
		return nil, err
	}

	// Get total customers
	err = db.conn.QueryRow("SELECT COUNT(*) FROM customers").Scan(&stats.TotalCustomers)
	if err != nil {
		return nil, err
	}

	// Get today's transactions and revenue
	todayQuery := `
		SELECT 
			COUNT(*) as today_transactions,
			SUM(service_fee) as today_revenue
		FROM transactions 
		WHERE DATE(created_at) = CURRENT_DATE
	`

	err = db.conn.QueryRow(todayQuery).Scan(&stats.TodayTransactions, &stats.TodayRevenue)
	if err != nil {
		// If no transactions today, set to 0
		stats.TodayTransactions = 0
		stats.TodayRevenue = 0
	}

	return stats, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}
