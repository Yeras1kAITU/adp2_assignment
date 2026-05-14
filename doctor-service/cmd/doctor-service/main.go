package main

import (
	"log"
	"os"

	"doctor-service/internal/app"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:password@localhost:5432/doctor_db?sslmode=disable"
	}

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	grpcPort := os.Getenv("GRPC_PORT")
	if grpcPort == "" {
		grpcPort = ":8081"
	}

	application, err := app.NewApp(dbURL, natsURL, redisURL, grpcPort)
	if err != nil {
		log.Fatal("Failed to create app:", err)
	}

	log.Println("Doctor Service starting on", grpcPort)
	log.Println("Connected to PostgreSQL, NATS, and Redis")

	if err := application.Run(); err != nil {
		log.Fatal("Failed to start doctor service:", err)
	}
}
