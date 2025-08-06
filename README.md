# Paybill Integration System

A Go-based system that integrates with Paybill APIs (specifically Safaricom M-Pesa) to automatically handle deposits and withdrawals with configurable service fees.

## Features

- **Automatic Deposit Processing**: When customers deposit money via Paybill, the system automatically deducts a service fee and credits the net amount to their balance
- **Withdrawal Processing**: Customers can withdraw money through the API, with withdrawal fees automatically deducted
- **Fee Management**: Configurable deposit and withdrawal fees
- **Transaction History**: Complete audit trail of all transactions
- **Customer Management**: Automatic customer creation and balance tracking
- **RESTful API**: Clean API endpoints for all operations

## Fee Structure Example

- **Deposit**: Customer deposits KES 1,000 → Service fee KES 30 → Customer balance KES 970
- **Withdrawal**: Customer withdraws KES 970 → Service fee KES 30 → Customer receives KES 940

## Prerequisites

- Go 1.19 or later
- PostgreSQL 12 or later
- Safaricom M-Pesa Developer Account (for production)

## Installation

1. **Clone or create the project structure** (already done if you're reading this)

2. **Install dependencies**:
   ```bash
   go mod tidy
   ```

3. **Set up PostgreSQL database**:
   ```sql
   CREATE DATABASE paybill_system;
   CREATE USER paybill_user WITH PASSWORD 'your_password';
   GRANT ALL PRIVILEGES ON DATABASE paybill_system TO paybill_user;
   ```

4. **Configure environment variables**:
   ```bash
   cp .env.example .env
   # Edit .env with your actual configuration
   ```

5. **Run the application**:
   ```bash
   go run main.go
   ```

## Configuration

All configuration is done through environment variables. See `.env.example` for all available options.

### Key Configuration Options

- **DEPOSIT_FEE**: Service fee for deposits (default: 30.0 KES)
- **WITHDRAWAL_FEE**: Service fee for withdrawals (default: 30.0 KES)
- **PAYBILL_CONSUMER_KEY/SECRET**: Your M-Pesa API credentials
- **PAYBILL_CALLBACK_URL**: URL where M-Pesa will send callbacks

## API Endpoints

### 1. Health Check
```http
GET /health
```
Returns system health status.

### 2. Check Balance
```http
GET /api/balance?phone_number=254700000000
```
Returns customer balance.

### 3. Process Withdrawal
```http
POST /api/withdraw
Content-Type: application/json

{
  "phone_number": "254700000000",
  "amount": 970
}
```
Processes a withdrawal request.

### 4. Get Transaction History
```http
GET /api/transactions?phone_number=254700000000&limit=10
```
Returns customer transaction history.

### 5. Paybill Callback (M-Pesa Integration)
```http
POST /callback
```
Endpoint for receiving M-Pesa payment notifications.

### 6. Test Deposit (Development Only)
```http
POST /api/test/deposit
Content-Type: application/json

{
  "phone_number": "254700000000",
  "amount": 1000,
  "first_name": "John",
  "last_name": "Doe"
}
```
Creates a test deposit for development purposes.

## Database Schema

The system automatically creates the following tables:

### customers
- `id` (UUID, Primary Key)
- `phone_number` (Unique)
- `name`
- `balance`
- `created_at`
- `updated_at`

### transactions
- `id` (UUID, Primary Key)
- `customer_id` (Foreign Key)
- `type` (deposit/withdrawal)
- `amount` (Original amount)
- `service_fee` (Fee deducted)
- `net_amount` (Final amount)
- `status` (pending/completed/failed)
- `paybill_ref` (M-Pesa reference)
- `description`
- `created_at`
- `updated_at`

## Flow Examples

### Deposit Flow
1. Customer sends KES 1,000 to your Paybill number
2. M-Pesa sends callback to `/callback` endpoint
3. System processes deposit:
   - Deducts KES 30 service fee
   - Credits KES 970 to customer balance
   - Records transaction in database
4. Customer balance is now KES 970

### Withdrawal Flow
1. Customer requests withdrawal of KES 970 via API
2. System validates balance and processes:
   - Deducts KES 970 from customer balance
   - Deducts KES 30 withdrawal fee
   - Sends KES 940 to customer via M-Pesa B2C API
   - Records transaction in database
3. Customer receives KES 940, balance is now KES 0

## Development and Testing

### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...
```

### Testing with cURL

1. **Create a test deposit**:
```bash
curl -X POST http://localhost:8080/api/test/deposit \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "254700000000",
    "amount": 1000,
    "first_name": "John",
    "last_name": "Doe"
  }'
```

2. **Check balance**:
```bash
curl "http://localhost:8080/api/balance?phone_number=254700000000"
```

3. **Process withdrawal**:
```bash
curl -X POST http://localhost:8080/api/withdraw \
  -H "Content-Type: application/json" \
  -d '{
    "phone_number": "254700000000",
    "amount": 970
  }'
```

## Production Deployment

1. **Set up proper database**:
   - Use managed PostgreSQL service
   - Configure proper backup and monitoring

2. **Configure M-Pesa credentials**:
   - Obtain production API keys from Safaricom
   - Set up proper SSL certificates for callbacks

3. **Set up reverse proxy** (nginx example):
```nginx
server {
    listen 80;
    server_name your-domain.com;
    
    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

4. **Environment variables**:
   - Use proper secret management
   - Set `PAYBILL_API_BASE_URL=https://api.safaricom.co.ke` for production

## Security Considerations

1. **API Authentication**: Add proper API authentication for production
2. **Rate Limiting**: Implement rate limiting on API endpoints
3. **Input Validation**: All inputs are validated, but add additional security layers
4. **Audit Logging**: All transactions are logged with timestamps
5. **SSL/TLS**: Use HTTPS for all production traffic

## Monitoring and Logging

The application logs all important events:
- Deposit processing
- Withdrawal requests
- API calls
- Error conditions

Recommended monitoring:
- Database connection health
- API response times
- Transaction success rates
- Balance reconciliation

## Troubleshooting

### Common Issues

1. **Database connection failed**:
   - Check PostgreSQL is running
   - Verify connection string in environment variables

2. **M-Pesa API errors**:
   - Verify API credentials
   - Check callback URL is accessible
   - Review M-Pesa API logs

3. **Balance discrepancies**:
   - Check transaction logs
   - Verify fee calculations
   - Review database consistency

### Log Locations

All logs are written to stdout. In production, redirect to appropriate log files:
```bash
./paybill-system 2>&1 | tee /var/log/paybill-system.log
```

## License

This project is intended for educational and development purposes. Please ensure compliance with all applicable financial regulations in your jurisdiction.

## Support

For issues and questions:
1. Check the logs for error messages
2. Verify configuration settings
3. Test with the development endpoints
4. Review M-Pesa API documentation for integration issues
