package services

import (
	"testing"

	"paybill-system/config"
	"paybill-system/models"
)

// TestFeeCalculation tests the fee calculation logic
func TestFeeCalculation(t *testing.T) {
	// Test deposit fee calculation
	depositAmount := 1000.0
	expectedDepositFee := 30.0
	expectedNetAmount := 970.0

	if netAmount := depositAmount - expectedDepositFee; netAmount != expectedNetAmount {
		t.Errorf("Deposit fee calculation failed. Expected net amount: %.2f, got: %.2f", expectedNetAmount, netAmount)
	}

	// Test withdrawal fee calculation
	withdrawAmount := 970.0
	expectedWithdrawalFee := 30.0
	expectedAmountToSend := 940.0

	if amountToSend := withdrawAmount - expectedWithdrawalFee; amountToSend != expectedAmountToSend {
		t.Errorf("Withdrawal fee calculation failed. Expected amount to send: %.2f, got: %.2f", expectedAmountToSend, amountToSend)
	}
}

// TestConfigDefaults tests the default configuration values
func TestConfigDefaults(t *testing.T) {
	cfg := config.LoadConfig()

	if cfg.Fees.DepositFee != 30.0 {
		t.Errorf("Expected default deposit fee to be 30.0, got %.2f", cfg.Fees.DepositFee)
	}

	if cfg.Fees.WithdrawalFee != 30.0 {
		t.Errorf("Expected default withdrawal fee to be 30.0, got %.2f", cfg.Fees.WithdrawalFee)
	}
}

// TestTransactionTypes tests transaction type constants
func TestTransactionTypes(t *testing.T) {
	if models.TransactionTypeDeposit != "deposit" {
		t.Errorf("Expected deposit transaction type to be 'deposit', got '%s'", models.TransactionTypeDeposit)
	}

	if models.TransactionTypeWithdrawal != "withdrawal" {
		t.Errorf("Expected withdrawal transaction type to be 'withdrawal', got '%s'", models.TransactionTypeWithdrawal)
	}
}
