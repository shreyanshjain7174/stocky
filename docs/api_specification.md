# Stocky API Specification

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
Currently no authentication required (development mode).

---

## Endpoints

### 1. Health Check

```
GET /health
```

**Response 200:**
```json
{
    "status": "healthy",
    "service": "stocky",
    "version": "1.0.0"
}
```

---

### 2. Create Reward

```
POST /api/v1/reward
```

**Request Headers:**
```
Content-Type: application/json
```

**Request Body:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| user_id | string (UUID) | Yes | User receiving the reward |
| stock_symbol | string | Yes | Stock symbol (e.g., RELIANCE, TCS) |
| quantity | number | Yes | Number of shares (supports decimals) |
| reason | string | Yes | ONBOARDING, REFERRAL, MILESTONE, TRADING, BONUS |
| idempotency_key | string | No | Unique key to prevent duplicate requests |

**Example Request:**
```json
{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "RELIANCE",
    "quantity": 2.5,
    "reason": "REFERRAL",
    "idempotency_key": "ref-user123-2025-12-25"
}
```

**Response 201:**
```json
{
    "reward_id": "47ca08ec-dd08-4830-ac43-eaf8d861eb95",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "stock_symbol": "RELIANCE",
    "quantity": "2.5",
    "price_at_reward": "2421.1429",
    "total_value_inr": "6052.8573",
    "created_at": "2025-12-25T23:55:37.680578+05:30"
}
```

**Error Responses:**
- 400: Invalid quantity or reason
- 404: User or stock not found
- 500: Internal server error

---

### 3. Get Today's Stocks

```
GET /api/v1/today-stocks/:userId
```

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| userId | string (UUID) | User ID |

**Response 200:**
```json
{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "date": "2025-12-25",
    "rewards": [
        {
            "reward_id": "47ca08ec-dd08-4830-ac43-eaf8d861eb95",
            "user_id": "550e8400-e29b-41d4-a716-446655440000",
            "stock_symbol": "RELIANCE",
            "quantity": "2.5",
            "price_at_reward": "2421.1429",
            "reason": "REFERRAL",
            "idempotency_key": "ref-test-001",
            "created_at": "2025-12-25T23:55:37.680578+05:30"
        }
    ]
}
```

---

### 4. Get Historical INR Values

```
GET /api/v1/historical-inr/:userId
```

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| userId | string (UUID) | User ID |

**Response 200:**
```json
{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "history": [
        {"date": "2025-12-24", "total_inr_value": "15000.50"},
        {"date": "2025-12-23", "total_inr_value": "14800.25"}
    ]
}
```

**Note:** Only includes days before today. Today's values are in /stats endpoint.

---

### 5. Get Stats

```
GET /api/v1/stats/:userId
```

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| userId | string (UUID) | User ID |

**Response 200:**
```json
{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "today_rewards": {
        "RELIANCE": "2.5",
        "TCS": "1.5",
        "INFOSYS": "3"
    },
    "current_portfolio_value_inr": "16190.1729"
}
```

---

### 6. Get Portfolio

```
GET /api/v1/portfolio/:userId
```

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| userId | string (UUID) | User ID |

**Response 200:**
```json
{
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "holdings": [
        {
            "stock_symbol": "RELIANCE",
            "quantity": "2.5",
            "current_price": "2421.1429",
            "value_inr": "6052.8573"
        },
        {
            "stock_symbol": "TCS",
            "quantity": "1.5",
            "current_price": "3860.8476",
            "value_inr": "5791.2714"
        }
    ],
    "total_value_inr": "16190.1729"
}
```

---

## Error Response Format

All errors follow this format:

```json
{
    "error": "Error message here",
    "details": "Optional additional details"
}
```

## Available Stock Symbols

| Symbol | Company |
|--------|---------|
| RELIANCE | Reliance Industries Ltd |
| TCS | Tata Consultancy Services Ltd |
| INFOSYS | Infosys Ltd |
| HDFCBANK | HDFC Bank Ltd |
| ICICIBANK | ICICI Bank Ltd |
| HINDUNILVR | Hindustan Unilever Ltd |
| BHARTIARTL | Bharti Airtel Ltd |
| ITC | ITC Ltd |
| KOTAKBANK | Kotak Mahindra Bank Ltd |
| LT | Larsen & Toubro Ltd |

## Reward Reasons

| Reason | Description |
|--------|-------------|
| ONBOARDING | New user signup reward |
| REFERRAL | Referral program reward |
| MILESTONE | Trading milestone achievement |
| TRADING | Trading activity reward |
| BONUS | Special bonus reward |
