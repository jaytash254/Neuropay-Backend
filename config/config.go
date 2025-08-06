package config

import (
	"os"
	"strconv"
)

// Config holds all configuration for the application
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Paybill  PaybillConfig
	Fees     FeeConfig
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port string
	Host string
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// PaybillConfig holds Paybill API configuration
type PaybillConfig struct {
	ConsumerKey    string
	ConsumerSecret string
	BusinessShortCode string
	Passkey        string
	CallbackURL    string
	APIBaseURL     string
}

// FeeConfig holds fee configuration
type FeeConfig struct {
	DepositFee       float64
	WithdrawalFee    float64
	DepositFeeType   string  // "fixed" or "percentage"
	WithdrawalFeeType string // "fixed" or "percentage"
	DepositFeeRate   float64 // percentage rate (e.g., 3.0 for 3%)
	WithdrawalFeeRate float64 // percentage rate (e.g., 3.0 for 3%)
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	// Legacy fixed fee support
	depositFee, _ := strconv.ParseFloat(getEnv("DEPOSIT_FEE", "30.0"), 64)
	withdrawalFee, _ := strconv.ParseFloat(getEnv("WITHDRAWAL_FEE", "30.0"), 64)
	
	// New percentage-based fee configuration
	depositFeeType := getEnv("DEPOSIT_FEE_TYPE", "percentage")
	withdrawalFeeType := getEnv("WITHDRAWAL_FEE_TYPE", "percentage")
	depositFeeRate, _ := strconv.ParseFloat(getEnv("DEPOSIT_FEE_RATE", "3.0"), 64)
	withdrawalFeeRate, _ := strconv.ParseFloat(getEnv("WITHDRAWAL_FEE_RATE", "3.0"), 64)

	return &Config{
		Server: ServerConfig{
			Port: getEnv("SERVER_PORT", "8080"),
			Host: getEnv("SERVER_HOST", "localhost"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "password"),
			DBName:   getEnv("DB_NAME", "paybill_system"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Paybill: PaybillConfig{
			ConsumerKey:       getEnv("PAYBILL_CONSUMER_KEY", ""),
			ConsumerSecret:    getEnv("PAYBILL_CONSUMER_SECRET", ""),
			BusinessShortCode: getEnv("PAYBILL_BUSINESS_SHORTCODE", ""),
			Passkey:          getEnv("PAYBILL_PASSKEY", ""),
			CallbackURL:      getEnv("PAYBILL_CALLBACK_URL", "http://localhost:8080/callback"),
			APIBaseURL:       getEnv("PAYBILL_API_BASE_URL", "https://sandbox.safaricom.co.ke"),
		},
		Fees: FeeConfig{
			DepositFee:        depositFee,
			WithdrawalFee:     withdrawalFee,
			DepositFeeType:    depositFeeType,
			WithdrawalFeeType: withdrawalFeeType,
			DepositFeeRate:    depositFeeRate,
			WithdrawalFeeRate: withdrawalFeeRate,
		},
	}
}

// CalculateDepositFee calculates the deposit fee based on configuration
func (f *FeeConfig) CalculateDepositFee(amount float64) float64 {
	if f.DepositFeeType == "percentage" {
		return amount * (f.DepositFeeRate / 100.0)
	}
	return f.DepositFee
}

// CalculateWithdrawalFee calculates the withdrawal fee based on configuration
func (f *FeeConfig) CalculateWithdrawalFee(amount float64) float64 {
	if f.WithdrawalFeeType == "percentage" {
		return amount * (f.WithdrawalFeeRate / 100.0)
	}
	return f.WithdrawalFee
}

// getEnv gets an environment variable with a fallback value
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
