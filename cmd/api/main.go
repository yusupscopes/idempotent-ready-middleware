package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"idempotent-transfer/internal/database"
	"idempotent-transfer/internal/middleware"

	_ "github.com/lib/pq" // Postgres driver
	"github.com/redis/go-redis/v9"
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

type TransferRequest struct {
	FromID int     `json:"from_id"`
	ToID   int     `json:"to_id"`
	Amount float64 `json:"amount"`
}

func main() {
	dbDSN := getEnv("DB_DSN", "postgres://admin:password@localhost:5432/transfer?sslmode=disable")
	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	serverAddr := getEnv("SERVER_ADDR", ":8080")

	// Connect to Postgres
	db, err := sql.Open("postgres", dbDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatal("postgres unreachable: ", err)
	}
	repo := &database.TransferRepo{DB: db}

	// Connect to Redis
	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatal("redis unreachable: ", err)
	}

	// Setup Router (Go 1.22+)
	mux := http.NewServeMux()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req TransferRequest
		json.NewDecoder(r.Body).Decode(&req)
		idemKey := r.Header.Get("Idempotency-Key")

		// Execute the ACID transaction
		err := repo.Transfer(r.Context(), req.FromID, req.ToID, req.Amount, idemKey)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"message": "Transfer successful"}`))
	})

	// Wrap the handler with our Redis middleware
	mux.Handle("POST /transfer", middleware.Idempotency(rdb)(handler))

	log.Println("Server running on", serverAddr)
	log.Fatal(http.ListenAndServe(serverAddr, mux))
}