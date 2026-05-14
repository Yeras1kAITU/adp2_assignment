package jobqueue

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type WorkerPool struct {
	jobQueue    chan *Job
	workerCount int
	idempotency *IdempotencyStore
	gatewayURL  string
	ctx         context.Context
	cancel      context.CancelFunc
}

func NewWorkerPool(workerCount int, idempotency *IdempotencyStore, gatewayURL string) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())

	return &WorkerPool{
		jobQueue:    make(chan *Job, 100),
		workerCount: workerCount,
		idempotency: idempotency,
		gatewayURL:  gatewayURL,
		ctx:         ctx,
		cancel:      cancel,
	}
}

func (wp *WorkerPool) Start() {
	for i := 0; i < wp.workerCount; i++ {
		go wp.worker(i)
	}
	log.Printf("Worker pool started with %d workers", wp.workerCount)
}

func (wp *WorkerPool) Stop() {
	wp.cancel()
	close(wp.jobQueue)
	log.Println("Worker pool stopped")
}

func (wp *WorkerPool) Enqueue(job *Job) {
	select {
	case wp.jobQueue <- job:
		logJob(job, "enqueued", 0, nil)
	default:
		log.Printf("Job queue full, dropping job: %s", job.IdempotencyKey)
	}
}

func (wp *WorkerPool) worker(id int) {
	for job := range wp.jobQueue {
		wp.processJob(job, id)
	}
}

func (wp *WorkerPool) processJob(job *Job, workerID int) {
	logJob(job, "processing", job.Attempt, nil)

	// Check idempotency
	ctx := context.Background()
	processed, err := wp.idempotency.IsProcessed(ctx, job.IdempotencyKey)
	if err != nil {
		log.Printf("Idempotency check error: %v", err)
	}

	if processed {
		log.Printf("Job already processed, dropping: %s", job.IdempotencyKey)
		return
	}

	// Call gateway with retry
	for attempt := job.Attempt; attempt <= 3; attempt++ {
		success, err := wp.callGateway(job)
		if success {
			wp.idempotency.MarkProcessed(ctx, job.IdempotencyKey)
			logJob(job, "success", attempt, nil)
			return
		}

		if attempt < 3 {
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			logJob(job, "retry", attempt, err)
			time.Sleep(backoff)
			job.Attempt = attempt + 1
		} else {
			logDeadLetter(job, err)
		}
	}
}

func (wp *WorkerPool) callGateway(job *Job) (bool, error) {
	payload := map[string]interface{}{
		"idempotency_key": job.IdempotencyKey,
		"channel":         job.Channel,
		"recipient":       job.Recipient,
		"message":         job.Message,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}

	resp, err := http.Post(wp.gatewayURL+"/notify", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		return true, nil
	}

	return false, fmt.Errorf("gateway returned %d", resp.StatusCode)
}

func logJob(job *Job, status string, attempt int, err error) {
	entry := map[string]interface{}{
		"time":    time.Now().Format(time.RFC3339),
		"level":   getLevel(status),
		"job_id":  job.IdempotencyKey,
		"attempt": attempt,
		"status":  status,
	}

	if err != nil {
		entry["error"] = err.Error()
	}

	jsonLog, _ := json.Marshal(entry)
	log.Println(string(jsonLog))
}

func logDeadLetter(job *Job, err error) {
	entry := map[string]interface{}{
		"time":           time.Now().Format(time.RFC3339),
		"level":          "error",
		"job_id":         job.IdempotencyKey,
		"status":         "dead_letter",
		"error":          err.Error(),
		"appointment_id": job.AppointmentID,
		"doctor_id":      job.DoctorID,
	}

	jsonLog, _ := json.Marshal(entry)
	log.Println(string(jsonLog))
}

func getLevel(status string) string {
	switch status {
	case "success":
		return "info"
	case "dead_letter":
		return "error"
	default:
		return "info"
	}
}
