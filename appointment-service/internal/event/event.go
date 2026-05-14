package event

import "time"

type AppointmentCreatedEvent struct {
	EventType  string    `json:"event_type"`
	OccurredAt time.Time `json:"occurred_at"`
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	DoctorID   string    `json:"doctor_id"`
	Status     string    `json:"status"`
}

func NewAppointmentCreatedEvent(id, title, doctorID, status string) *AppointmentCreatedEvent {
	return &AppointmentCreatedEvent{
		EventType:  "appointments.created",
		OccurredAt: time.Now(),
		ID:         id,
		Title:      title,
		DoctorID:   doctorID,
		Status:     status,
	}
}

type AppointmentStatusUpdatedEvent struct {
	EventType  string    `json:"event_type"`
	OccurredAt time.Time `json:"occurred_at"`
	ID         string    `json:"id"`
	OldStatus  string    `json:"old_status"`
	NewStatus  string    `json:"new_status"`
}

func NewAppointmentStatusUpdatedEvent(id, oldStatus, newStatus string) *AppointmentStatusUpdatedEvent {
	return &AppointmentStatusUpdatedEvent{
		EventType:  "appointments.status_updated",
		OccurredAt: time.Now(),
		ID:         id,
		OldStatus:  oldStatus,
		NewStatus:  newStatus,
	}
}
