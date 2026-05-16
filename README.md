# Crypto Payment Gateway

Backend service for handling cryptocurrency payments. Built this with Go and PostgreSQL to process payments across different blockchains.

## What it does

This gateway lets you accept crypto payments without dealing with the blockchain stuff yourself. Just call the API and it handles wallet creation, payment tracking, and notifications.

Currently supports:
- Bitcoin (BTC)
- Ethereum (ETH) 
- Binance Smart Chain (BNB)
- Stablecoins (USDT, USDC, DAI)
- TON

## Main features

- Creates wallets automatically for each payment
- Monitors transactions in real-time
- Sends webhooks when payments arrive
- Handles withdrawals
- Updates exchange rates from CoinGecko
- Simple API key authentication
- Everything encrypted and secure

## Project structure

```
cmd/
├── api/          - Main API server
├── worker/       - Background jobs for monitoring transactions
└── migrate/      - Database migration tool

internal/
├── api/          - HTTP handlers and routes
├── blockchain/   - Blockchain integrations (BTC, ETH, TON, etc)
├── models/       - Database models
├── repository/   - Database queries
├── service/      - Business logic
├── webhook/      - Webhook delivery
└── exchange/     - Exchange rate updates

pkg/
├── config/       - Config loading
├── logger/       - Logging setup
└── utils/        - Helper functions
```

## Getting started

You'll need:
- Go 1.18 or newer
- PostgreSQL 15+
- Docker (optional but easier)

### Quick setup with Docker

```bash
# Clone the repo
git clone <your-repo-url>
cd crypto-payment-gateway

# Copy env file and edit it
cp .env.example .env
nano .env

# Start everything
docker-compose up -d
```

That's it. API runs on port 8080.

### Manual setup

If you don't want Docker:

```bash
# Get dependencies
go mod download

# Create database
createdb crypto_gateway

# Run migrations
psql -d crypto_gateway -f migrations/001_create_tables.up.sql

# Start server
go run cmd/api/main.go
```

Make sure to set these in your `.env`:
- `DB_PASSWORD` - postgres password
- `ENCRYPTION_KEY` - 32 character key for encrypting private keys
- `ETHEREUM_RPC_URL` - get from Infura or Alchemy
- Other RPC URLs if you need them

## Using the API

Base URL: `http://localhost:8080/api/v1`

All requests need an API key except registration. Add it to headers:
```
Authorization: Bearer YOUR_API_KEY
```

### Register

First thing - create an account:

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"your@email.com"}'
```

Save the API key you get back. You'll need it for everything else.

### Create a wallet

```bash
curl -X POST http://localhost:8080/api/v1/wallets \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"currency":"BTC"}'
```

Returns a new Bitcoin address. Works for ETH, BNB, USDT, etc too.

### Check balance

```bash
curl http://localhost:8080/api/v1/wallets/WALLET_ID/balance \
  -H "Authorization: Bearer YOUR_API_KEY"
```

### List all wallets

```bash
curl http://localhost:8080/api/v1/wallets \
  -H "Authorization: Bearer YOUR_API_KEY"
```

Check `API_EXAMPLES.md` for more examples.

## Security

Private keys are encrypted with AES-256-GCM before storing. API keys get hashed with SHA-256. Rate limiting is set to 100 requests per minute per key.

Use HTTPS in production. Don't commit your `.env` file.

## Database

Main tables:
- `users` - accounts and API keys
- `wallets` - crypto addresses and encrypted private keys
- `payment_requests` - incoming payment tracking
- `transactions` - blockchain transaction records
- `webhooks` - notification delivery queue
- `exchange_rates` - cached price data
- `withdrawals` - outgoing payments

Check the migration files in `migrations/` for full schema.

## Configuration

Copy `.env.example` to `.env` and fill in:

```env
PORT=8080
DB_PASSWORD=your_postgres_password
ENCRYPTION_KEY=make-this-32-characters-long!!

# Get these from blockchain providers
ETHEREUM_RPC_URL=https://mainnet.infura.io/v3/YOUR_KEY
BSC_RPC_URL=https://bsc-dataseed.binance.org
TON_RPC_URL=https://toncenter.com/api/v2/jsonRPC
```

## What's working

- User registration and API key management
- Wallet generation for BTC, ETH, BNB, TON
- Balance checking
- Basic transaction monitoring
- Exchange rate updates

## Still building

- Payment request endpoints
- Full webhook system
- Withdrawal processing
- ERC20/BEP20 token transfers
- Admin panel
- Better monitoring

## Troubleshooting

**Can't connect to database?**
```bash
pg_isready
psql -h localhost -U postgres -d crypto_gateway
```

**Build errors?**
```bash
go mod tidy
go mod download
```

**Docker issues?**
```bash
docker-compose down
docker-compose build --no-cache
docker-compose up -d
```

## License

MIT

Feel free to use this however you want. If you find bugs or want to add features, PRs are welcome.
