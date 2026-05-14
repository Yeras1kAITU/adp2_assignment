package jobqueue

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

type Job struct {
	IdempotencyKey string    `json:"idempotency_key"`
	AppointmentID  string    `json:"appointment_id"`
	DoctorID       string    `json:"doctor_id"`
	OccurredAt     time.Time `json:"occurred_at"`
	Channel        string    `json:"channel"`
	Recipient      string    `json:"recipient"`
	Message        string    `json:"message"`
	Attempt        int       `json:"attempt"`
}

func NewJob(appointmentID, doctorID string, occurredAt time.Time) *Job {
	idempotencyKey := generateIdempotencyKey(appointmentID, doctorID, occurredAt)

	message := fmt.Sprintf("Your appointment %s is complete.", appointmentID)
	if doctorID != "unknown" {
		message = fmt.Sprintf("Your appointment %s with doctor %s is complete.", appointmentID, doctorID)
	}

	return &Job{
		IdempotencyKey: idempotencyKey,
		AppointmentID:  appointmentID,
		DoctorID:       doctorID,
		OccurredAt:     occurredAt,
		Channel:        "email",
		Recipient:      "patient@clinic.kz",
		Message:        message,
		Attempt:        1,
	}
}

func generateIdempotencyKey(appointmentID, doctorID string, occurredAt time.Time) string {
	data := fmt.Sprintf("appointment_%s_%s_%s", appointmentID, doctorID, occurredAt.Format(time.RFC3339))
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (j *Job) ToJSON() (string, error) {
	data, err := json.Marshal(j)
	return string(data), err
}
