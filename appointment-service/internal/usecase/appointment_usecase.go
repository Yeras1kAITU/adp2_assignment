package usecase

import (
	"context"
	"errors"
	"time"

	"appointment-service/internal/event"
	"appointment-service/internal/model"
	"appointment-service/internal/repository"

	"github.com/google/uuid"
)

type AppointmentUseCase struct {
	appointmentRepo repository.AppointmentRepository
	doctorClient    DoctorClient
	eventPublisher  event.EventPublisher
}

func NewAppointmentUseCase(
	appointmentRepo repository.AppointmentRepository,
	doctorClient DoctorClient,
	eventPublisher event.EventPublisher,
) *AppointmentUseCase {
	return &AppointmentUseCase{
		appointmentRepo: appointmentRepo,
		doctorClient:    doctorClient,
		eventPublisher:  eventPublisher,
	}
}

func (uc *AppointmentUseCase) CreateAppointment(ctx context.Context, req *model.CreateAppointmentRequest) (*model.Appointment, error) {
	if req.Title == "" {
		return nil, errors.New("title is required")
	}
	if req.DoctorID == "" {
		return nil, errors.New("doctor_id is required")
	}

	err := uc.doctorClient.VerifyDoctorExists(ctx, req.DoctorID)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	appointment := &model.Appointment{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		DoctorID:    req.DoctorID,
		Status:      model.StatusNew,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	err = uc.appointmentRepo.Create(ctx, appointment)
	if err != nil {
		return nil, err
	}

	go func() {
		event := event.NewAppointmentCreatedEvent(
			appointment.ID,
			appointment.Title,
			appointment.DoctorID,
			string(appointment.Status),
		)
		_ = uc.eventPublisher.Publish(context.Background(), "appointments.created", event)
	}()

	return appointment, nil
}

func (uc *AppointmentUseCase) GetAppointment(ctx context.Context, id string) (*model.Appointment, error) {
	if id == "" {
		return nil, errors.New("appointment ID is required")
	}
	return uc.appointmentRepo.GetByID(ctx, id)
}

func (uc *AppointmentUseCase) GetAllAppointments(ctx context.Context) ([]*model.Appointment, error) {
	return uc.appointmentRepo.GetAll(ctx)
}

func (uc *AppointmentUseCase) UpdateAppointmentStatus(ctx context.Context, id, newStatusStr string) (*model.Appointment, error) {
	if id == "" {
		return nil, errors.New("appointment ID is required")
	}

	appointment, err := uc.appointmentRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	oldStatus := appointment.Status
	newStatus := model.Status(newStatusStr)

	if !newStatus.IsValid() {
		return nil, errors.New("invalid status. Must be one of: new, in_progress, done")
	}

	if !appointment.Status.CanTransitionTo(newStatus) {
		return nil, errors.New("cannot transition from done back to another status")
	}

	appointment.Status = newStatus
	appointment.UpdatedAt = time.Now()

	err = uc.appointmentRepo.Update(ctx, appointment)
	if err != nil {
		return nil, err
	}

	go func() {
		event := event.NewAppointmentStatusUpdatedEvent(
			appointment.ID,
			string(oldStatus),
			string(newStatus),
		)
		_ = uc.eventPublisher.Publish(context.Background(), "appointments.status_updated", event)
	}()

	return appointment, nil
}
