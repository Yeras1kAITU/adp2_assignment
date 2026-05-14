package usecase

import (
	"context"
	"errors"
	"time"

	"doctor-service/internal/event"
	"doctor-service/internal/model"
	"doctor-service/internal/repository"

	"github.com/google/uuid"
)

type DoctorUseCase struct {
	doctorRepo     repository.DoctorRepository
	eventPublisher event.EventPublisher
}

func NewDoctorUseCase(doctorRepo repository.DoctorRepository, eventPublisher event.EventPublisher) *DoctorUseCase {
	return &DoctorUseCase{
		doctorRepo:     doctorRepo,
		eventPublisher: eventPublisher,
	}
}

func (uc *DoctorUseCase) CreateDoctor(ctx context.Context, req *model.CreateDoctorRequest) (*model.Doctor, error) {
	if req.FullName == "" {
		return nil, errors.New("full_name is required")
	}
	if req.Email == "" {
		return nil, errors.New("email is required")
	}

	exists, err := uc.doctorRepo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("email already exists")
	}

	now := time.Now()
	doctor := &model.Doctor{
		ID:             uuid.New().String(),
		FullName:       req.FullName,
		Specialization: req.Specialization,
		Email:          req.Email,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	err = uc.doctorRepo.Create(ctx, doctor)
	if err != nil {
		return nil, err
	}

	go func() {
		event := event.NewDoctorCreatedEvent(doctor.ID, doctor.FullName, doctor.Specialization, doctor.Email)
		if err := uc.eventPublisher.Publish(context.Background(), "doctors.created", event); err != nil {
			// Log error but don't affect response
			_ = err
		}
	}()

	return doctor, nil
}

func (uc *DoctorUseCase) GetDoctor(ctx context.Context, id string) (*model.Doctor, error) {
	if id == "" {
		return nil, errors.New("doctor ID is required")
	}
	return uc.doctorRepo.GetByID(ctx, id)
}

func (uc *DoctorUseCase) GetAllDoctors(ctx context.Context) ([]*model.Doctor, error) {
	return uc.doctorRepo.GetAll(ctx)
}
