package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notification-service/internal/jobqueue"

	"github.com/nats-io/nats.go"
)

func main() {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	gatewayURL := os.Getenv("GATEWAY_URL")
	if gatewayURL == "" {
		gatewayURL = "http://localhost:8080"
	}

	workerPoolSize := 3

	log.Println("Notification Service starting...")

	conn, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatal("Failed to connect to NATS:", err)
	}
	defer conn.Close()
	log.Println("Connected to NATS")

	idempotency, err := jobqueue.NewIdempotencyStore(redisURL)
	if err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v", err)
	} else {
		log.Println("Connected to Redis")
	}

	workerPool := jobqueue.NewWorkerPool(workerPoolSize, idempotency, gatewayURL)
	workerPool.Start()
	defer workerPool.Stop()

	subjects := []string{
		"doctors.created",
		"appointments.created",
		"appointments.status_updated",
	}

	for _, subject := range subjects {
		_, err := conn.Subscribe(subject, func(msg *nats.Msg) {
			var event map[string]interface{}
			if err := json.Unmarshal(msg.Data, &event); err != nil {
				log.Printf("Failed to parse message: %v", err)
				return
			}

			logEntry := map[string]interface{}{
				"time":    time.Now().Format(time.RFC3339),
				"subject": subject,
				"event":   event,
			}
			jsonLog, _ := json.Marshal(logEntry)
			log.Println(string(jsonLog))

			// Check for appointment completion
			if subject == "appointments.status_updated" {
				newStatus, ok := event["new_status"]
				if !ok {
					log.Printf("No new_status field in event")
					return
				}

				if newStatus == "done" {
					// Safely extract fields with type checking
					appointmentID, ok := event["id"].(string)
					if !ok {
						log.Printf("id field is not a string or missing")
						return
					}

					doctorID, ok := event["doctor_id"].(string)
					if !ok {
						log.Printf("doctor_id not found in status_updated event, using placeholder")
						doctorID = "unknown"
					}

					occurredAtStr, ok := event["occurred_at"].(string)
					if !ok {
						occurredAtStr = time.Now().Format(time.RFC3339)
					}

					occurredAt, err := time.Parse(time.RFC3339, occurredAtStr)
					if err != nil {
						occurredAt = time.Now()
					}

					log.Printf("Appointment completed: id=%s, doctor_id=%s", appointmentID, doctorID)

					job := jobqueue.NewJob(appointmentID, doctorID, occurredAt)
					workerPool.Enqueue(job)
				}
			}
		})

		if err != nil {
			log.Fatal("Failed to subscribe:", err)
		}
		log.Printf("Subscribed to: %s", subject)
	}

	log.Println("Notification Service is running. Waiting for events...")
	log.Println("Press Ctrl+C to stop")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down Notification Service...")
}
