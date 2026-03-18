package main

import (
	"bytes"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	const numRequests = 50
	const url = "http://localhost:8080/transfer"
	const idempotencyKey = "portfolio-chaos-key-999" // Same key for all requests!
	
	// Transfer $100 from User 1 to User 2
	payload := []byte(`{"from_id": 1, "to_id": 2, "amount": 100.00}`)

	var wg sync.WaitGroup
	
	// We use atomic counters to safely track results across multiple goroutines
	var successCount int32
	var conflictCount int32
	var errorCount int32

	fmt.Printf("🚀 Firing %d concurrent requests with the SAME Idempotency-Key...\n", numRequests)

	// Launch all requests at the exact same time
	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		
		go func(threadID int) {
			defer wg.Done()

			req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
			if err != nil {
				atomic.AddInt32(&errorCount, 1)
				return
			}
			
			req.Header.Set("Idempotency-Key", idempotencyKey)
			req.Header.Set("Content-Type", "application/json")

			client := &http.Client{Timeout: 5 * time.Second}
			resp, err := client.Do(req)
			if err != nil {
				atomic.AddInt32(&errorCount, 1)
				return
			}
			defer resp.Body.Close()

			// Record the outcome
			if resp.StatusCode == http.StatusOK {
				atomic.AddInt32(&successCount, 1)
				fmt.Printf("🟢 Thread %02d: SUCCESS (200 OK) - Money moved!\n", threadID)
			} else if resp.StatusCode == http.StatusConflict {
				atomic.AddInt32(&conflictCount, 1)
				// Commenting this out to avoid terminal spam, but it works!
				// fmt.Printf("🟡 Thread %02d: REJECTED (409 Conflict)\n", threadID)
			} else {
				atomic.AddInt32(&errorCount, 1)
				fmt.Printf("🔴 Thread %02d: ERROR (%d)\n", threadID, resp.StatusCode)
			}
		}(i)
	}

	// Wait for all 50 concurrent requests to finish
	wg.Wait()

	// The Moment of Truth
	fmt.Println("\n--- 📊 Chaos Test Results ---")
	fmt.Printf("Total Requests Sent: %d\n", numRequests)
	fmt.Printf("Successful Transfers (200): %d\n", successCount)
	fmt.Printf("Rejected Duplicates (409): %d\n", conflictCount)
	fmt.Printf("Other Errors: %d\n", errorCount)
	
	fmt.Println("\n--- ⚖️ System Verdict ---")
	if successCount == 1 && conflictCount == numRequests-1 {
		fmt.Println("✅ PERFECT: Idempotency held! Exactly ONE transaction was processed.")
		fmt.Println("   The Redis lock successfully blocked all race conditions.")
	} else {
		fmt.Println("❌ FAILED: Multiple transactions slipped through or zero succeeded.")
	}
}

