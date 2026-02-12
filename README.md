# Billing Engine - Loan System

A billing engine for micro-lending platform built with Go, featuring secure payment token system with Redis.

## Quick Start

```bash
# Start services (MySQL + Redis)
make up or docker-compose up -d

# Tidy dependencies
make tidy

# Start App
make run

# Run tests
make test

# Stop services
make down or docker-compose down
```

## Features

- ✅ Loan creation with auto-generated payment schedules
- ✅ **Secure payment token system** (server-generated, 5-min expiry)
- ✅ Outstanding balance tracking
- ✅ Delinquency detection (2+ consecutive missed payments)
- ✅ Health check endpoint

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| POST | `/loans` | Create loan |
| GET | `/loans/{id}/payment-token` | Get payment token |
| POST | `/loans/payments` | Make payment with token |
| GET | `/loans/{id}/outstanding` | Get outstanding amount |
| GET | `/loans/{id}/delinquent` | Check delinquency |

> 📖 **Full API Documentation:** See [`docs/API_DOCUMENTATION.md`](docs/API_DOCUMENTATION.md)  
> 📬 **Postman Collection:** Import [`docs/Billing Engine.postman_collection.json`](docs/Billing%20Engine.postman_collection.json)

## Payment Flow

```
1. GET /loans/{id}/payment-token  →  Get token with week & amount info
2. POST /loans/payments           →  Submit payment with token
```

**Why token-based?** Prevents client from bypassing idempotency by generating their own keys. Server controls when and how much can be paid.

## Quick API Examples

```bash
# Health check
curl http://localhost:8080/health

# Create loan
curl -X POST http://localhost:8080/loans \
  -H "Content-Type: application/json" \
  -d '{"principal":5000000,"interest_rate_pct":10,"tenure_weeks":50,"start_date":"2025-01-06T00:00:00Z"}'

# Get payment token
curl http://localhost:8080/loans/{LOAN_ID}/payment-token

# Make payment with token
curl -X POST http://localhost:8080/loans/payments \
  -H "Content-Type: application/json" \
  -d '{"token":"YOUR_TOKEN_HERE"}'
```

## Commands

| Command | Description                                   |
|---------|-----------------------------------------------|
| `make up` | Start services (MySQL + Redis)           |
| `make down` | Stop services                              |
| `make run` | Run app locally (requires MySQL & Redis running) |
| `make test` | Run unit tests                                |
| `make logs` | View app logs                                 |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_PORT` | `8080` | HTTP server port |
| `DB_HOST` | `localhost` | MySQL host |
| `DB_PORT` | `3306` | MySQL port |
| `DB_USER` | `billing` | MySQL user |
| `DB_PASSWORD` | `billing_secret` | MySQL password |
| `DB_NAME` | `billing_engine` | MySQL database |
| `REDIS_HOST` | `localhost` | Redis host |
| `REDIS_PORT` | `6379` | Redis port |

## Project Structure

```
.
├── main.go                  # Entry point
├── domain/                  # Business logic & entities
│   ├── dto/                 # Data transfer objects
│   └── ...
├── delivery/http/           # HTTP handlers & routing
│   ├── exception/           # Error handling
│   ├── response/            # Response formatting
│   └── validation/          # Request validation
├── usecase/                 # Application services
├── infrastructure/
│   ├── config/              # Configuration
│   ├── redis/               # Redis client & token storage
│   └── repository/          # Database repositories
├── docs/                    # Documentation
│   ├── API_DOCUMENTATION.md # Full API docs
│   └── *.postman_collection.json
├── api/
│   └── swagger.yaml         # OpenAPI spec
└── migrations/              # Database migrations
```

## Tech Stack

- **Go** - Language
- **Chi** - HTTP router
- **MySQL** - Loan storage
- **Redis** - Payment token storage
- **Docker Compose** - Container orchestration

## License

MIT

