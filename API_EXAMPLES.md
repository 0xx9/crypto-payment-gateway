# API Examples - Crypto Payment Gateway

Complete examples for all API endpoints.

## Base URL
```
http://localhost:8080/api/v1
```

## 1. User Registration

Create a new user and get API credentials.

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "merchant@example.com"
  }'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "user_id": "uuid-here",
    "email": "merchant@example.com",
    "api_key": "your-api-key-here",
    "api_secret": "your-api-secret-here"
  },
  "message": "Save your API key and secret securely. The secret will not be shown again."
}
```

⚠️ **Important:** Save the API key immediately. It won't be shown again.

## 2. Create Wallets

### Bitcoin Wallet
```bash
curl -X POST http://localhost:8080/api/v1/wallets \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"currency": "BTC"}'
```

### Ethereum Wallet
```bash
curl -X POST http://localhost:8080/api/v1/wallets \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"currency": "ETH"}'
```

### BNB Wallet
```bash
curl -X POST http://localhost:8080/api/v1/wallets \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"currency": "BNB"}'
```

### TON Wallet
```bash
curl -X POST http://localhost:8080/api/v1/wallets \
  -H "Authorization: Bearer b36aeae0ac2d68ef8322e2e3d62fe7d7e824d8f47ef05cb69e1d8de7f6fdcd46" \
  -H "Content-Type: application/json" \
  -d '{"currency": "TON"}'
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": "wallet-uuid",
    "user_id": "user-uuid",
    "currency": "BTC",
    "address": "bc1q...",
    "balance": 0,
    "blockchain_network": "bitcoin",
    "derivation_path": "m/44'/0'/0'/0/0",
    "status": "active",
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

## 3. List All Wallets

```bash
curl http://localhost:8080/api/v1/wallets \
  -H "Authorization: Bearer YOUR_API_KEY"
```

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "id": "wallet-1-uuid",
      "currency": "BTC",
      "address": "bc1q...",
      "balance": 0.5,
      "blockchain_network": "bitcoin",
      "status": "active"
    },
    {
      "id": "wallet-2-uuid",
      "currency": "ETH",
      "address": "0x...",
      "balance": 1.25,
      "blockchain_network": "ethereum",
      "status": "active"
    }
  ]
}
```

## 4. Get Specific Wallet

```bash
curl http://localhost:8080/api/v1/wallets/WALLET_ID \
  -H "Authorization: Bearer YOUR_API_KEY"
```

## 5. Check Wallet Balance

```bash
curl http://localhost:8080/api/v1/wallets/WALLET_ID/balance \
  -H "Authorization: Bearer YOUR_API_KEY"
```

**Response:**
```json
{
  "success": true,
  "data": {
    "wallet_id": "wallet-uuid",
    "currency": "BTC",
    "balance": 0.5,
    "address": "bc1q..."
  }
}
```

## 6. Health Check

```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "healthy",
  "service": "crypto-payment-gateway"
}
```

## Supported Currencies

| Currency | Code | Network | Type |
|----------|------|---------|------|
| Bitcoin | BTC | Bitcoin | Native |
| Ethereum | ETH | Ethereum | Native |
| Binance Coin | BNB | BSC | Native |
| Tether | USDT | Ethereum/BSC | Token |
| USD Coin | USDC | Ethereum | Token |
| Dai | DAI | Ethereum | Token |
| TON | TON | TON | Native |

## Error Responses

### 401 Unauthorized
```json
{
  "error": "missing authorization header"
}
```

### 400 Bad Request
```json
{
  "error": "currency is required"
}
```

### 403 Forbidden
```json
{
  "error": "access denied"
}
```

### 404 Not Found
```json
{
  "error": "wallet not found"
}
```

### 500 Internal Server Error
```json
{
  "error": "internal server error message"
}
```

## Rate Limiting

- **Limit:** 100 requests per minute per API key
- **Headers:** Check `X-RateLimit-*` headers in response

## Best Practices

1. **Store API Keys Securely**
   - Never commit to version control
   - Use environment variables
   - Rotate keys periodically

2. **Handle Errors Gracefully**
   - Check response status codes
   - Implement retry logic for 5xx errors
   - Log all API interactions

3. **Monitor Balances**
   - Check balances before transactions
   - Set up alerts for low balances
   - Keep track of pending transactions

4. **Use HTTPS in Production**
   - Never use HTTP for API calls
   - Validate SSL certificates
   - Use secure connections

## Integration Example (Node.js)

```javascript
const axios = require('axios');

const API_BASE = 'http://localhost:8080/api/v1';
const API_KEY = 'your-api-key-here';

// Create a wallet
async function createWallet(currency) {
  try {
    const response = await axios.post(
      `${API_BASE}/wallets`,
      { currency },
      {
        headers: {
          'Authorization': `Bearer ${API_KEY}`,
          'Content-Type': 'application/json'
        }
      }
    );
    return response.data;
  } catch (error) {
    console.error('Error creating wallet:', error.response.data);
    throw error;
  }
}

// Get wallet balance
async function getBalance(walletId) {
  try {
    const response = await axios.get(
      `${API_BASE}/wallets/${walletId}/balance`,
      {
        headers: {
          'Authorization': `Bearer ${API_KEY}`
        }
      }
    );
    return response.data;
  } catch (error) {
    console.error('Error getting balance:', error.response.data);
    throw error;
  }
}

// Usage
(async () => {
  const wallet = await createWallet('BTC');
  console.log('Created wallet:', wallet.data.address);
  
  const balance = await getBalance(wallet.data.id);
  console.log('Balance:', balance.data.balance, 'BTC');
})();
```

## Integration Example (Python)

```python
import requests

API_BASE = 'http://localhost:8080/api/v1'
API_KEY = 'your-api-key-here'

headers = {
    'Authorization': f'Bearer {API_KEY}',
    'Content-Type': 'application/json'
}

# Create wallet
def create_wallet(currency):
    response = requests.post(
        f'{API_BASE}/wallets',
        json={'currency': currency},
        headers=headers
    )
    return response.json()

# Get balance
def get_balance(wallet_id):
    response = requests.get(
        f'{API_BASE}/wallets/{wallet_id}/balance',
        headers=headers
    )
    return response.json()

# Usage
if __name__ == '__main__':
    wallet = create_wallet('ETH')
    print(f"Created wallet: {wallet['data']['address']}")
    
    balance = get_balance(wallet['data']['id'])
    print(f"Balance: {balance['data']['balance']} ETH")
```

## Webhooks (Coming Soon)

```bash
# Register webhook
curl -X POST http://localhost:8080/api/v1/webhooks \
  -H "Authorization: Bearer YOUR_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://your-site.com/webhook",
    "events": ["payment.received", "payment.confirmed"]
  }'
```

## Support

For issues or questions:
- GitHub Issues: [link]
- Email: support@example.com
- Documentation: [link]
