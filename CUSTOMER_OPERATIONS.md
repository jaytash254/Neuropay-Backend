# Customer Operations Commands - Paybill System

This guide shows all the commands customers can use to interact with the paybill system.

## Base URL
```
http://localhost:8080
```

## 1. DEPOSIT MONEY (Test Mode)

**Endpoint:** `POST /api/test/deposit`

**Description:** Simulates a customer depositing money via M-Pesa Paybill

**Command:**
```bash
curl -X POST http://localhost:8080/api/test/deposit \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "254712345678",
    "amount": 1000,
    "first_name": "John",
    "last_name": "Doe"
  }'
```

**Response:**
```json
{
  "status": "success",
  "message": "Test deposit processed successfully"
}
```

**Fee Structure:**
- **Deposit Fee:** 3% of transaction amount
- **Customer receives:** Amount - (Amount × 3%)
- **Examples:** 
  - Deposit KES 100 → Fee KES 3.00 → Customer gets KES 97.00
  - Deposit KES 1000 → Fee KES 30.00 → Customer gets KES 970.00
  - Deposit KES 10000 → Fee KES 300.00 → Customer gets KES 9700.00

---

## 2. CHECK BALANCE

**Endpoint:** `GET /api/balance`

**Description:** Check customer account balance

**Command:**
```bash
curl "http://localhost:8080/api/balance?phone_number=254712345678"
```

**Response:**
```json
{
  "phone_number": "254712345678",
  "balance": 970
}
```

---

## 3. WITHDRAW MONEY

**Endpoint:** `POST /api/withdraw`

**Description:** Process a withdrawal request (sends money to customer via M-Pesa B2C)

**Command:**
```bash
curl -X POST http://localhost:8080/api/withdraw \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "254712345678",
    "amount": 500
  }'
```

**Successful Response:**
```json
{
  "success": true,
  "message": "Withdrawal processed successfully",
  "transaction_id": "uuid-here",
  "amount_sent": 470,
  "service_fee": 30,
  "balance": 470
}
```

**Error Response:**
```json
{
  "success": false,
  "message": "Insufficient balance. Available: KES 970.00, Requested: KES 1500.00"
}
```

**Fee Structure:**
- **Withdrawal Fee:** 3% of transaction amount
- **Customer receives:** Requested Amount - (Requested Amount × 3%)
- **Examples:**
  - Withdraw KES 100 → Fee KES 3.00 → Customer gets KES 97.00
  - Withdraw KES 500 → Fee KES 15.00 → Customer gets KES 485.00
  - Withdraw KES 1000 → Fee KES 30.00 → Customer gets KES 970.00

---

## 4. VIEW TRANSACTION HISTORY

**Endpoint:** `GET /api/transactions`

**Description:** Get customer's transaction history

**Command:**
```bash
curl "http://localhost:8080/api/transactions?phone_number=254712345678&limit=10"
```

**Response:**
```json
{
  "phone_number": "254712345678",
  "count": 2,
  "transactions": [
    {
      "id": "transaction-uuid",
      "customer_id": "customer-uuid",
      "type": "deposit",
      "amount": 1000,
      "service_fee": 30,
      "net_amount": 970,
      "status": "completed",
      "paybill_ref": "TEST123456",
      "description": "Deposit of KES 1000.00 with service fee KES 30.00",
      "created_at": "2025-08-06T23:58:44.608559Z",
      "updated_at": "2025-08-06T23:58:44.608559Z"
    }
  ]
}
```

---

## 5. HEALTH CHECK

**Endpoint:** `GET /health`

**Description:** Check if the system is running

**Command:**
```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "healthy",
  "service": "paybill-system"
}
```

---

## Complete Customer Workflow Examples

### Example 1: New Customer Flow
```bash
# 1. Customer deposits KES 1000
curl -X POST http://localhost:8080/api/test/deposit \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "254700123456",
    "amount": 1000,
    "first_name": "Mary",
    "last_name": "Johnson"
  }'

# 2. Check balance (should be KES 970)
curl "http://localhost:8080/api/balance?phone_number=254700123456"

# 3. Withdraw KES 500
curl -X POST http://localhost:8080/api/withdraw \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "254700123456",
    "amount": 500
  }'

# 4. Check final balance (should be KES 470)
curl "http://localhost:8080/api/balance?phone_number=254700123456"

# 5. View transaction history
curl "http://localhost:8080/api/transactions?phone_number=254700123456"
```

### Example 2: Multiple Deposits
```bash
# First deposit
curl -X POST http://localhost:8080/api/test/deposit \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "254701234567",
    "amount": 500,
    "first_name": "Peter",
    "last_name": "Kimani"
  }'

# Second deposit (adds to existing balance)
curl -X POST http://localhost:8080/api/test/deposit \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "254701234567",
    "amount": 800,
    "first_name": "Peter",
    "last_name": "Kimani"
  }'

# Check total balance (should be (500-30) + (800-30) = 1240)
curl "http://localhost:8080/api/balance?phone_number=254701234567"
```

### Example 3: Error Scenarios
```bash
# Try to withdraw more than available balance
curl -X POST http://localhost:8080/api/withdraw \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "254700123456",
    "amount": 10000
  }'

# Check balance for non-existent customer
curl "http://localhost:8080/api/balance?phone_number=254799999999"
```

---

## Transaction Status Codes

- **completed:** Transaction processed successfully
- **pending:** Transaction initiated but not yet processed
- **failed:** Transaction failed due to an error

## Error Codes

- **400 Bad Request:** Invalid request format or missing required fields
- **404 Not Found:** Customer not found
- **500 Internal Server Error:** Server error during processing

---

## Fee Configuration

The system fees are configurable via environment variables:

- `DEPOSIT_FEE=30.0` (KES)
- `WITHDRAWAL_FEE=30.0` (KES)

## Testing with Different Amounts

```bash
# Small amounts
curl -X POST http://localhost:8080/api/test/deposit \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "254700000001", "amount": 100, "first_name": "Test", "last_name": "User"}'

# Large amounts  
curl -X POST http://localhost:8080/api/test/deposit \
  -H "Content-Type: application/json" \
  -d '{"phone_number": "254700000002", "amount": 50000, "first_name": "Big", "last_name": "Spender"}'
```

## Production Notes

In production:
- The `/api/test/deposit` endpoint should be removed or secured
- Real deposits come through M-Pesa callbacks to `/callback`
- Withdrawals use actual M-Pesa B2C API
- Proper authentication and rate limiting should be implemented
