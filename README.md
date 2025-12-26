# Stocky - Stock Rewards API

A REST API for managing stock rewards where users earn shares of Indian stocks as incentives for actions like onboarding, referrals, or trading milestones.

## Features

- Record stock rewards for users
- Track today's stock rewards
- View historical INR portfolio values
- Get portfolio statistics and holdings
- Double-entry ledger system for financial tracking
- Hourly price updates with in-memory caching

## Tech Stack

- **Language:** Go 1.21+
- **Framework:** Gin
- **Database:** PostgreSQL
- **Logging:** Logrus

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 14+
- pgAdmin (optional, for database management)

## Quick Start

### 1. Clone the repository

```bash
git clone https://github.com/shreyanshjain7174/stocky.git
cd stocky
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Set up the database

Create the database:
```sql
CREATE DATABASE assignment;
```

Run migrations (in order):
```bash
psql -U postgres -d assignment -f migrations/001_create_users.sql
psql -U postgres -d assignment -f migrations/002_create_stocks.sql
psql -U postgres -d assignment -f migrations/003_create_rewards.sql
psql -U postgres -d assignment -f migrations/004_create_accounts.sql
psql -U postgres -d assignment -f migrations/005_create_ledger_entries.sql
psql -U postgres -d assignment -f migrations/006_create_price_history.sql
```

Or run all at once:
```bash
for f in migrations/*.sql; do psql -U postgres -d assignment -f "$f"; done
```

### 4. Configure environment

Copy the example environment file:
```bash
cp .env.example .env
```

Update `.env` with your database credentials:
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=assignment
DB_SSLMODE=disable
SERVER_PORT=8080
```

### 5. Run the server

```bash
go run cmd/api/main.go
```

The server will start at `http://localhost:8080`

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/api/v1/reward` | Create a stock reward |
| GET | `/api/v1/today-stocks/:userId` | Get today's rewards |
| GET | `/api/v1/historical-inr/:userId` | Get historical INR values |
| GET | `/api/v1/stats/:userId` | Get portfolio statistics |
| GET | `/api/v1/portfolio/:userId` | Get detailed holdings |

## API Documentation

### POST /api/v1/reward

Create a stock reward for a user.

**Request:**
```json
{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "RELIANCE",
    "quantity": 2.5,
    "reason": "REFERRAL",
    "idempotency_key": "unique-key-123"
}
```

**Response (201):**
```json
{
    "reward_id": "uuid",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "RELIANCE",
    "quantity": 2.5,
    "price_at_reward": 2450.75,
    "total_value_inr": 6126.88,
    "created_at": "2025-12-25T10:30:00Z"
}
```

**Reward Reasons:** `ONBOARDING`, `REFERRAL`, `MILESTONE`, `TRADING`, `BONUS`

### GET /api/v1/today-stocks/:userId

Get all rewards for a user for today.

**Response (200):**
```json
{
    "user_id": "uuid",
    "date": "2025-12-25",
    "rewards": [
        {
            "reward_id": "uuid",
            "stock_symbol": "RELIANCE",
            "quantity": 2.5,
            "price_at_reward": 2450.75,
            "created_at": "2025-12-25T10:30:00Z"
        }
    ]
}
```

### GET /api/v1/historical-inr/:userId

Get INR value of portfolio for past days.

**Response (200):**
```json
{
    "user_id": "uuid",
    "history": [
        {"date": "2025-12-24", "total_inr_value": 15000.50},
        {"date": "2025-12-23", "total_inr_value": 14800.25}
    ]
}
```

### GET /api/v1/stats/:userId

Get portfolio statistics.

**Response (200):**
```json
{
    "user_id": "uuid",
    "today_rewards": {
        "RELIANCE": 2.5,
        "TCS": 1.0
    },
    "current_portfolio_value_inr": 25000.75
}
```

### GET /api/v1/portfolio/:userId

Get detailed portfolio holdings.

**Response (200):**
```json
{
    "user_id": "uuid",
    "holdings": [
        {
            "stock_symbol": "RELIANCE",
            "quantity": 5.5,
            "current_price": 2460.00,
            "value_inr": 13530.00
        }
    ],
    "total_value_inr": 24931.50
}
```

## Database Schema

### Tables

- **users** - User information
- **stocks** - Stock symbols and metadata
- **rewards** - Reward events
- **accounts** - Ledger accounts
- **ledger_entries** - Double-entry ledger
- **price_history** - Historical stock prices

### Double-Entry Ledger

When a reward is created, the system generates balanced ledger entries:

| Account | Entry Type | Description |
|---------|------------|-------------|
| User Stock Account | CREDIT | Stock units credited to user |
| Company Cash | DEBIT | Cost of stock purchase |
| Brokerage Fee | DEBIT | Broker fees (0.2%) |
| STT | DEBIT | Securities Transaction Tax (0.1%) |
| GST | DEBIT | GST on brokerage (18% of brokerage) |

## Edge Cases Handled

### Idempotency
- Supports `idempotency_key` in reward requests
- Duplicate requests with same key return existing reward
- Database UNIQUE constraint prevents race conditions

### Data Precision
- Stock quantities: `NUMERIC(18,6)` for fractional shares
- INR amounts: `NUMERIC(18,4)` for financial precision

## Project Structure

```
stocky/
├── cmd/api/main.go          # Entry point
├── internal/
│   ├── config/              # Configuration
│   ├── handler/             # HTTP handlers
│   ├── service/             # Business logic
│   ├── repository/          # Data access
│   ├── model/               # Domain models
│   ├── cache/               # Price cache
│   └── middleware/          # Logging
├── migrations/              # SQL migrations
├── postman/                 # Postman collection
└── docs/                    # Documentation
```

## Testing with Postman

1. Import `postman/stocky_collection.json`
2. Set environment variable `base_url` to `http://localhost:8080`
3. Use the test user ID: `550e8400-e29b-41d4-a716-446655440000`

## Scaling Considerations

Current design handles:
- 1M+ users
- 50K daily rewards
- 500K daily reads

For higher scale:
- Add read replicas for GET endpoints
- Partition tables by date
- Use Redis for distributed caching

## License

MIT
