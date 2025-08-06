#!/bin/bash

# Quick start script for Paybill System

echo "🚀 Starting Paybill System..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.19 or later."
    exit 1
fi

# Check if PostgreSQL is running (optional, for local development)
if command -v psql &> /dev/null; then
    echo "✅ PostgreSQL found"
else
    echo "⚠️  PostgreSQL not found. Make sure you have a PostgreSQL database available."
fi

# Set default environment variables if not set
export DB_HOST=${DB_HOST:-localhost}
export DB_PORT=${DB_PORT:-5432}
export DB_USER=${DB_USER:-postgres}
export DB_PASSWORD=${DB_PASSWORD:-password}
export DB_NAME=${DB_NAME:-paybill_system}
export DB_SSLMODE=${DB_SSLMODE:-disable}

export SERVER_HOST=${SERVER_HOST:-localhost}
export SERVER_PORT=${SERVER_PORT:-8080}

export DEPOSIT_FEE=${DEPOSIT_FEE:-30.0}
export WITHDRAWAL_FEE=${WITHDRAWAL_FEE:-30.0}

export PAYBILL_CALLBACK_URL=${PAYBILL_CALLBACK_URL:-http://localhost:8080/callback}
export PAYBILL_API_BASE_URL=${PAYBILL_API_BASE_URL:-https://sandbox.safaricom.co.ke}

echo "📋 Configuration:"
echo "   Server: $SERVER_HOST:$SERVER_PORT"
echo "   Database: $DB_HOST:$DB_PORT/$DB_NAME"
echo "   Deposit Fee: KES $DEPOSIT_FEE"
echo "   Withdrawal Fee: KES $WITHDRAWAL_FEE"
echo ""

# Build the application
echo "🔨 Building application..."
go build -o paybill-system .

if [ $? -eq 0 ]; then
    echo "✅ Build successful"
    echo ""
    echo "🌟 Starting Paybill System server..."
    echo "   Visit http://$SERVER_HOST:$SERVER_PORT/health to check if it's running"
    echo "   Press Ctrl+C to stop"
    echo ""
    
    # Start the server
    ./paybill-system
else
    echo "❌ Build failed"
    exit 1
fi
