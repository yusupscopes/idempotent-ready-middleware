CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    balance DECIMAL(15,2) NOT NULL CHECK (balance >= 0) -- Database-level constraint prevents negative balances
);

CREATE TABLE idempotency_keys (
    key VARCHAR(255) PRIMARY KEY,
    response_status INT,
    response_body JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Seed two users with $1000 each
INSERT INTO users (balance) VALUES (1000.00), (1000.00);