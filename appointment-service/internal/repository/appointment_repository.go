package repository

import (
	"context"

	"appointment-service/internal/model"
)

type AppointmentRepository interface {
	Create(ctx context.Context, appointment *model.Appointment) error
	GetByID(ctx context.Context, id string) (*model.Appointment, error)
	GetAll(ctx context.Context) ([]*model.Appointment, error)
	Update(ctx context.Context, appointment *model.Appointment) error
}
