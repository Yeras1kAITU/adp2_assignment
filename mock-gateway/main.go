package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"
)

type NotifyRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	Channel        string `json:"channel"`
	Recipient      string `json:"recipient"`
	Message        string `json:"message"`
}

type NotifyResponse struct {
	Status string `json:"status"`
}

var (
	processedKeys = sync.Map{}
	randGen       = rand.New(rand.NewSource(time.Now().UnixNano()))
)

func notifyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req NotifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Log request
	logEntry := map[string]interface{}{
		"time":   time.Now().Format(time.RFC3339),
		"method": "POST",
		"path":   "/notify",
		"body":   req,
	}
	jsonLog, _ := json.Marshal(logEntry)
	log.Println(string(jsonLog))

	// Simulate 20% failure rate
	if randGen.Intn(100) < 20 {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(NotifyResponse{Status: "service_unavailable"})
		return
	}

	// Check idempotency
	if _, exists := processedKeys.Load(req.IdempotencyKey); exists {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(NotifyResponse{Status: "duplicate"})
		return
	}

	// Store idempotency key
	processedKeys.Store(req.IdempotencyKey, time.Now())

	// Process notification (simulate)
	log.Printf("✅ Notification sent: channel=%s, recipient=%s, message=%s",
		req.Channel, req.Recipient, req.Message)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(NotifyResponse{Status: "accepted"})
}

func main() {
	port := os.Getenv("GATEWAY_PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/notify", notifyHandler)

	log.Printf("Mock Notification Gateway starting on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
