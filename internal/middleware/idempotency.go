package middleware

import (
	"context"
	"net/http"
	"time"
	"github.com/redis/go-redis/v9"
)

func Idempotency(rdb *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
				return
			}

			ctx := context.Background()
			
			// Try to set the lock. NX means "Only set if it does NOT exist"
			// This prevents race conditions where two requests arrive at the exact same millisecond.
			acquired, err := rdb.SetNX(ctx, "lock:"+key, "IN_PROGRESS", 10*time.Second).Result()
			if err != nil || !acquired {
				http.Error(w, "Conflict: Request already processing or completed", http.StatusConflict)
				return
			}

			// If we acquired the lock, proceed to the handler
			next.ServeHTTP(w, r)
		})
	}
}