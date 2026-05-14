package repository

import (
	"appointment-service/internal/model"
	"context"
	"errors"
	"sync"
)

type MemoryAppointmentRepository struct {
	appointments map[string]*model.Appointment
	mu           sync.RWMutex
}

func NewMemoryAppointmentRepository() *MemoryAppointmentRepository {
	return &MemoryAppointmentRepository{
		appointments: make(map[string]*model.Appointment),
		mu:           sync.RWMutex{},
	}
}

func (r *MemoryAppointmentRepository) Create(ctx context.Context, appointment *model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.appointments[appointment.ID] = appointment
	return nil
}

func (r *MemoryAppointmentRepository) GetByID(ctx context.Context, id string) (*model.Appointment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	appointment, exists := r.appointments[id]
	if !exists {
		return nil, errors.New("appointment not found")
	}
	return appointment, nil
}

func (r *MemoryAppointmentRepository) GetAll(ctx context.Context) ([]*model.Appointment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	appointments := make([]*model.Appointment, 0, len(r.appointments))
	for _, appointment := range r.appointments {
		appointments = append(appointments, appointment)
	}
	return appointments, nil
}

func (r *MemoryAppointmentRepository) Update(ctx context.Context, appointment *model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.appointments[appointment.ID]; !exists {
		return errors.New("appointment not found")
	}
	r.appointments[appointment.ID] = appointment
	return nil
}
