# 🚀 Enterprise-Grade API Idempotency in Go

![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-4169E1?style=flat&logo=postgresql)
![Redis](https://img.shields.io/badge/Redis-7-DC382D?style=flat&logo=redis)

A production-ready Transfer API demonstrating **"exactly-once" processing** for financial transactions. This project solves the classic distributed systems problem: preventing double-charging when users double-click "Pay" or when mobile networks automatically retry timed-out requests.

## 🧠 The Business Value

In financial systems, moving money "at-least-once" is unacceptable. If a user tries to transfer $100 and the network drops the response, an automatic retry could accidentally transfer $200.

This system guarantees **Exactly-Once Processing**. No matter how many times a POST `/transfer` request is duplicated, the database only moves the money exactly once, returning the cached success response for all subsequent retries.

## 🏗️ Architecture & Tech Stack

- **Golang:** Handles high-concurrency API requests natively.
- **Redis (In-Flight Locking):** Acts as the gatekeeper. Uses atomic `SETNX` operations to block concurrent race conditions (e.g., two identical requests arriving at the exact same millisecond).
- **PostgreSQL (ACID Transactions):** Guarantees strong consistency. Uses `SELECT ... FOR UPDATE` row-level locking to prevent concurrent balance modifications, and commits the money movement and the idempotency key in a single, atomic transaction.
- **Docker:** Containerized infrastructure for reproducible environments.

## ⚙️ How the Idempotency Flow Works

1. **Client Request:** The client sends a unique UUID in the `Idempotency-Key` header.
2. **The Redis Gatekeeper (Middleware):** The server checks Redis. If the key exists, it rejects the request (`409 Conflict`) to prevent processing an "in-flight" transaction. If not, it sets a short-lived lock.
3. **The ACID Transaction:** The server deducts the sender, credits the receiver, and saves the `Idempotency-Key` to the Postgres database **in a single transaction**. If any step fails, everything rolls back.

---

## 🌪️ Chaos Engineering: The Concurrency Stress Test

To prove the system is genuinely idempotent, this repository includes a multi-threaded stress test (`scripts/transfer.go`) that simulates a severe network retry storm.

The script fires **50 simultaneous transfer requests** at the exact same millisecond using the **exact same Idempotency-Key**.

**The Results:**

```text
🚀 Firing 50 concurrent requests with the SAME Idempotency-Key...
🟢 Thread 12: SUCCESS (200 OK) - Money moved!
🟡 Thread 01: REJECTED (409 Conflict)
🟡 Thread 02: REJECTED (409 Conflict)
... [47 more conflicts] ...

--- 📊 Chaos Test Results ---
Total Requests Sent: 50
Successful Transfers (200): 1
Rejected Duplicates (409): 49

✅ PERFECT: Idempotency held! Exactly ONE transaction was processed.
```

The Redis middleware successfully catches the 49 duplicate race conditions before they ever reach the database, protecting the core infrastructure from being overwhelmed.

---

## 🚀 Quick Start

**1. Start the stack (Postgres, Redis, and API)**

```bash
docker-compose up -d
```

The API will be available at `http://localhost:8080`. To run the API locally instead (e.g. for development), start only the dependencies:

```bash
docker-compose up -d postgres redis
go run cmd/api/main.go
```

**2. Run the Chaos Stress Test**

Open a new terminal and run the concurrency test (ensure the API is up on port 8080):

```bash
go run scripts/transfer.go
```
