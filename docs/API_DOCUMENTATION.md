# BillingEngine API Documentation

**Version:** 1.0.0  
**Base URL:** `http://localhost:8080`  
**Last Updated:** February 12, 2026

---

## Table of Contents

1. [Overview](#overview)
2. [Authentication](#authentication)
3. [Response Format](#response-format)
4. [Error Handling](#error-handling)
5. [Endpoints](#endpoints)
   - [Health Check](#1-health-check)
   - [Create Loan](#2-create-loan)
   - [Get Payment Token](#3-get-payment-token)
   - [Make Payment with Token](#4-make-payment-with-token)
   - [Make Payment (Legacy - Deprecated)](#5-make-payment-legacy---deprecated)
   - [Get Outstanding Amount](#6-get-outstanding-amount)
   - [Check Delinquency Status](#7-check-delinquency-status)
6. [Payment Flow Comparison](#payment-flow-comparison)
7. [Why We Deprecated the Legacy Payment API](#why-we-deprecated-the-legacy-payment-api)

---

## Overview

BillingEngine API adalah RESTful API untuk mengelola loan billing system. API ini menyediakan fitur:

- Pembuatan loan dengan jadwal pembayaran otomatis
- Pembayaran cicilan dengan sistem token yang aman
- Tracking outstanding amount
- Monitoring status delinquency

---

## Authentication

Saat ini API tidak memerlukan authentication.

---

## Response Format

### Success Response
```json
{
  "status_code": 200,
  "message": "descriptive success message",
  "data": {
    // response data
  }
}
```

### Error Response
```json
{
  "status_code": 400,
  "error_message": "descriptive error message"
}
```

---

## Error Handling

| Status Code | Description |
|-------------|-------------|
| 200 | Success |
| 201 | Created |
| 400 | Bad Request - Invalid input |
| 404 | Not Found - Resource doesn't exist |
| 409 | Conflict - Resource already exists or action conflicts |
| 410 | Gone - Resource expired (e.g., token) |
| 500 | Internal Server Error |

---

## Endpoints

### 1. Health Check

Check if the service is running and healthy.

**Endpoint:** `GET /health`

**Authentication:** Not required

**Request:**
```bash
curl -X GET "http://localhost:8080/health"
```

**Response (200 OK):**
```json
{
  "status_code": 200,
  "message": "service is healthy",
  "data": {
    "status": "healthy",
    "timestamp": "2026-02-12T10:30:00Z",
    "service": "BillingEngine",
    "version": "1.0.0"
  }
}
```

**Use Cases:**
- Docker/Kubernetes health probes
- Load balancer health checks
- Monitoring systems

---

### 2. Create Loan

Create a new loan with specified terms and generate payment schedule.

**Endpoint:** `POST /loans`

**Authentication:** Required (future)

**Request Body:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `principal` | integer | Yes | Loan principal amount in smallest currency unit |
| `interest_rate_pct` | float | Yes | Annual interest rate percentage |
| `tenure_weeks` | integer | Yes | Loan tenure in weeks |
| `start_date` | string | Yes | Loan start date (RFC3339 format) |

**Request:**
```bash
curl -X POST "http://localhost:8080/loans" \
     -H "Content-Type: application/json" \
     -d '{
       "principal": 5000000,
       "interest_rate_pct": 10.0,
       "tenure_weeks": 50,
       "start_date": "2025-01-06T00:00:00Z"
     }'
```

**Response (201 Created):**
```json
{
  "status_code": 201,
  "message": "loan created successfully",
  "data": {
    "id": "loan-abc123def456",
    "principal": 5000000,
    "interest_rate_pct": 10.0,
    "tenure_weeks": 50,
    "weekly_installment": 110000,
    "total_repayment": 5500000,
    "outstanding": 5500000,
    "status": "ACTIVE",
    "start_date": "2025-01-06T00:00:00Z",
    "schedule": [
      {
        "week": 1,
        "amount": 110000,
        "due_date": "2025-01-13T00:00:00Z"
      },
      {
        "week": 2,
        "amount": 110000,
        "due_date": "2025-01-20T00:00:00Z"
      }
      // ... more weeks
    ]
  }
}
```

**Error Responses:**

| Status | Error | Cause |
|--------|-------|-------|
| 400 | `principal must be positive` | Principal ≤ 0 |
| 400 | `tenure_weeks must be positive` | Tenure ≤ 0 |
| 400 | `start_date must be in RFC3339 format` | Invalid date format |
| 400 | `total repayment must be evenly divisible by tenure weeks` | Amount not divisible |

---

### 3. Get Payment Token

🆕 **NEW API** - Get a server-generated payment token for the next unpaid week.

**Endpoint:** `GET /loans/{loanID}/payment-token`

**Authentication:** Required (future)

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `loanID` | string | Unique loan identifier |

**Request:**
```bash
curl -X GET "http://localhost:8080/loans/loan-abc123/payment-token"
```

**Response (200 OK):**
```json
{
  "status_code": 200,
  "message": "payment token generated successfully",
  "data": {
    "token": "a1b2c3d4e5f6789012345678901234567890abcdef",
    "loan_id": "loan-abc123",
    "week": 1,
    "amount": 110000,
    "expires_at": "2026-02-12T10:35:00Z",
    "expires_in_seconds": 300
  }
}
```

**Response Fields:**
| Field | Type | Description |
|-------|------|-------------|
| `token` | string | Server-generated payment token (64 chars hex) |
| `loan_id` | string | Associated loan ID |
| `week` | integer | Week number this token is for |
| `amount` | integer | Exact payment amount required |
| `expires_at` | string | Token expiration timestamp (RFC3339) |
| `expires_in_seconds` | integer | Seconds until token expires |

**Token Behavior:**
- Token expires in **5 minutes** (300 seconds)
- Only **one active token per loan** at a time
- Calling again within 5 minutes returns the **same token**
- Token is **deleted after successful payment**

**Error Responses:**

| Status | Error | Cause |
|--------|-------|-------|
| 404 | `loan not found` | Invalid loan ID |
| 400 | `loan is already fully paid` | All weeks paid |
| 400 | `no outstanding weeks to pay` | No unpaid weeks |

---

### 4. Make Payment with Token

🆕 **NEW API** - Submit payment using server-generated token.

**Endpoint:** `POST /loans/payments`

**Authentication:** Required (future)

**Request Body:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `token` | string | Yes | Payment token from `/payment-token` endpoint |

**Request:**
```bash
curl -X POST "http://localhost:8080/loans/payments" \
     -H "Content-Type: application/json" \
     -d '{
       "token": "a1b2c3d4e5f6789012345678901234567890abcdef"
     }'
```

**Response (201 Created):**
```json
{
  "status_code": 201,
  "message": "payment recorded successfully",
  "data": {
    "id": "payment-xyz789",
    "loan_id": "loan-abc123",
    "amount": 110000,
    "week": 1,
    "paid_at": "2026-02-12T10:32:00Z",
    "idempotency_key": "a1b2c3d4e5f6789012345678901234567890abcdef"
  }
}
```

**Error Responses:**

| Status | Error | Cause |
|--------|-------|-------|
| 400 | `token is required` | Missing token in request |
| 404 | `payment token not found or expired` | Invalid or expired token |
| 410 | `payment token has expired` | Token TTL exceeded (5 min) |
| 409 | `week has already been paid` | Concurrent payment processed |

---

### 5. Make Payment (Legacy - Deprecated)

⚠️ **DEPRECATED** - Use [Get Payment Token](#3-get-payment-token) + [Make Payment with Token](#4-make-payment-with-token) instead.

**Endpoint:** `POST /loans/{loanID}/payments`

**Deprecation Notice:**
> This endpoint is deprecated and will be removed in a future version.
> Please migrate to the new token-based payment flow.
> See [Why We Deprecated the Legacy Payment API](#why-we-deprecated-the-legacy-payment-api) for details.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `loanID` | string | Unique loan identifier |

**Request Body:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `amount` | integer | Yes | Payment amount |
| `idempotency_key` | string | Yes | Client-generated unique key |

**Request:**
```bash
curl -X POST "http://localhost:8080/loans/loan-abc123/payments" \
     -H "Content-Type: application/json" \
     -d '{
       "amount": 110000,
       "idempotency_key": "client-generated-unique-key"
     }'
```

**Response (201 Created):**
```json
{
  "status_code": 201,
  "message": "payment recorded successfully",
  "data": {
    "id": "payment-xyz789",
    "loan_id": "loan-abc123",
    "amount": 110000,
    "week": 1,
    "paid_at": "2026-02-12T10:32:00Z",
    "idempotency_key": "client-generated-unique-key"
  }
}
```

---

### 6. Get Outstanding Amount

Get the remaining outstanding amount for a loan.

**Endpoint:** `GET /loans/{loanID}/outstanding`

**Authentication:** Required (future)

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `loanID` | string | Unique loan identifier |

**Request:**
```bash
curl -X GET "http://localhost:8080/loans/loan-abc123/outstanding"
```

**Response (200 OK):**
```json
{
  "status_code": 200,
  "message": "outstanding amount retrieved successfully",
  "data": {
    "loan_id": "loan-abc123",
    "outstanding": 5390000
  }
}
```

**Error Responses:**

| Status | Error | Cause |
|--------|-------|-------|
| 404 | `loan not found` | Invalid loan ID |

---

### 7. Check Delinquency Status

Check if a loan is currently delinquent (2+ consecutive missed payments).

**Endpoint:** `GET /loans/{loanID}/delinquent`

**Authentication:** Required (future)

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| `loanID` | string | Unique loan identifier |

**Request:**
```bash
curl -X GET "http://localhost:8080/loans/loan-abc123/delinquent"
```

**Response (200 OK):**
```json
{
  "status_code": 200,
  "message": "delinquency status retrieved successfully",
  "data": {
    "loan_id": "loan-abc123",
    "is_delinquent": false
  }
}
```

**Delinquency Rules:**
- A borrower is **delinquent** if they have **2 or more consecutive missed payments**
- Once caught up (no 2+ consecutive misses), delinquency status is cleared
- Status is calculated in real-time based on current date

**Error Responses:**

| Status | Error | Cause |
|--------|-------|-------|
| 404 | `loan not found` | Invalid loan ID |

---

## Payment Flow Comparison

### Legacy Flow (Deprecated) ❌

```
┌──────────┐                         ┌──────────┐
│  Client  │                         │  Server  │
└────┬─────┘                         └────┬─────┘
     │                                    │
     │  POST /loans/{id}/payments         │
     │  { amount, idempotency_key }       │
     │───────────────────────────────────>│
     │                                    │
     │  Payment Response                  │
     │<───────────────────────────────────│
     │                                    │
```

**Problems:**
- Client controls idempotency key
- Can send different keys for same payment
- No server-side rate limiting
- Risk of accidental double payments

### New Token Flow (Recommended) ✅

```
┌──────────┐                         ┌──────────┐
│  Client  │                         │  Server  │
└────┬─────┘                         └────┬─────┘
     │                                    │
     │  GET /loans/{id}/payment-token     │
     │───────────────────────────────────>│
     │                                    │
     │  { token, week, amount, expires }  │
     │<───────────────────────────────────│
     │                                    │
     │  POST /loans/payments              │
     │  { token }                         │
     │───────────────────────────────────>│
     │                                    │
     │  Payment Response                  │
     │<───────────────────────────────────│
     │                                    │
```

**Benefits:**
- Server generates and controls the token
- Token expires in 5 minutes
- Only one active token per loan
- Client knows exact week and amount
- Token deleted after use (single-use)

---

## Why We Deprecated the Legacy Payment API

### The Problem with Client-Generated Idempotency Keys

Dengan API lama, client mengirimkan `idempotency_key` sendiri:

```json
POST /loans/{id}/payments
{
  "amount": 110000,
  "idempotency_key": "client-key-1"
}
```

#### Masalah 1: Client Bisa Bypass Idempotency

```bash
# Payment 1 - Week 1
POST /payments { "amount": 110000, "idempotency_key": "key-1" }  ✅

# Payment 2 - Harusnya sama tapi client kirim key berbeda
POST /payments { "amount": 110000, "idempotency_key": "key-2" }  ✅ Week 2!

# Payment 3 - Terus berlanjut
POST /payments { "amount": 110000, "idempotency_key": "key-3" }  ✅ Week 3!
```

**Impact:** Client bisa membayar banyak week sekaligus dengan mengirim request berbeda, tanpa kontrol dari server.

#### Masalah 2: Tidak Ada Rate Limiting

API lama tidak memiliki mekanisme untuk membatasi frekuensi payment. Client bisa mengirim payment berulang kali.

#### Masalah 3: Client Tidak Tahu Week Yang Tepat

Client harus "menebak" week mana yang akan dibayar. Tidak ada informasi dari server tentang:
- Week berapa yang akan dibayar
- Berapa amount yang tepat
- Apakah masih ada week yang belum dibayar

#### Masalah 4: Race Condition

Jika dua request tiba bersamaan dengan key berbeda, keduanya bisa diproses untuk week berbeda.

### Solusi: Server-Generated Payment Token

#### Keamanan

| Aspek | Legacy | Token Flow |
|-------|--------|------------|
| Siapa generate key | Client ❌ | Server ✅ |
| Expiration | Tidak ada ❌ | 5 menit ✅ |
| Rate limiting | Tidak ada ❌ | Built-in ✅ |
| Single-use | Tidak ❌ | Ya ✅ |

#### Transparansi

Token response memberikan informasi lengkap:

```json
{
  "token": "abc123...",
  "week": 1,           // Week yang akan dibayar
  "amount": 110000,    // Amount yang tepat
  "expires_in": 300    // Waktu tersisa
}
```

Client tidak perlu menebak - server memberikan semua informasi yang diperlukan.

#### Atomic Operations

Token di-store di Redis dengan TTL dan operasi atomic:
- `SetNX` mencegah race condition
- Token dihapus setelah payment berhasil
- Hanya satu token aktif per loan

### Migration Guide

#### Before (Deprecated):
```javascript
// ❌ Old way
const payment = await fetch('/loans/abc123/payments', {
  method: 'POST',
  body: JSON.stringify({
    amount: 110000,
    idempotency_key: generateUUID()  // Client generates
  })
});
```

#### After (Recommended):
```javascript
// ✅ New way - Step 1: Get token
const tokenRes = await fetch('/loans/abc123/payment-token');
const { token, week, amount } = await tokenRes.json();

// Show user what they're paying
console.log(`Paying Week ${week}: ${amount}`);

// ✅ New way - Step 2: Submit payment
const payment = await fetch('/loans/payments', {
  method: 'POST',
  body: JSON.stringify({ token })  // Server-generated token
});
```

### Timeline

| Phase | Date | Action |
|-------|------|--------|
| Deprecation Announced | Feb 2026 | Legacy API marked deprecated |
| Migration Period | Feb-Aug 2026 | Both APIs available |
| Legacy Removal | Sep 2026 | Legacy API removed |

**Recommendation:** Migrate to the new token-based flow as soon as possible.

---

## Quick Reference

### All Endpoints

| Method | Endpoint | Description | Status |
|--------|----------|-------------|--------|
| GET | `/health` | Health check | ✅ Active |
| POST | `/loans` | Create loan | ✅ Active |
| GET | `/loans/{id}/payment-token` | Get payment token | ✅ **New** |
| POST | `/loans/payments` | Pay with token | ✅ **New** |
| POST | `/loans/{id}/payments` | Pay with key | ⚠️ **Deprecated** |
| GET | `/loans/{id}/outstanding` | Get outstanding | ✅ Active |
| GET | `/loans/{id}/delinquent` | Check delinquency | ✅ Active |

### cURL Examples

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

# Check outstanding
curl http://localhost:8080/loans/{LOAN_ID}/outstanding

# Check delinquency
curl http://localhost:8080/loans/{LOAN_ID}/delinquent
```

---

## Support

For questions or issues, contact Patra.

---

**Document Version:** 1.0.0  
**Last Updated:** February 12, 2026

