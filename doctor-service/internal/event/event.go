package event

import "time"

type DomainEvent interface {
	GetEventType() string
	GetOccurredAt() time.Time
}

type DoctorCreatedEvent struct {
	EventType      string    `json:"event_type"`
	OccurredAt     time.Time `json:"occurred_at"`
	ID             string    `json:"id"`
	FullName       string    `json:"full_name"`
	Specialization string    `json:"specialization"`
	Email          string    `json:"email"`
}

func NewDoctorCreatedEvent(id, fullName, specialization, email string) *DoctorCreatedEvent {
	return &DoctorCreatedEvent{
		EventType:      "doctors.created",
		OccurredAt:     time.Now(),
		ID:             id,
		FullName:       fullName,
		Specialization: specialization,
		Email:          email,
	}
}

func (e *DoctorCreatedEvent) GetEventType() string {
	return e.EventType
}

func (e *DoctorCreatedEvent) GetOccurredAt() time.Time {
	return e.OccurredAt
}
