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
	DepositFee    float64
	WithdrawalFee float64
}

// LoadConfig loads configuration from environment variables
func LoadConfig() *Config {
	depositFee, _ := strconv.ParseFloat(getEnv("DEPOSIT_FEE", "30.0"), 64)
	withdrawalFee, _ := strconv.ParseFloat(getEnv("WITHDRAWAL_FEE", "30.0"), 64)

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
			DepositFee:    depositFee,
			WithdrawalFee: withdrawalFee,
		},
	}
}

// getEnv gets an environment variable with a fallback value
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
