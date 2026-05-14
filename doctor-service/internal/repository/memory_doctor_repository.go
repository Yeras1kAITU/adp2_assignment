package repository

import (
	"context"
	"doctor-service/internal/model"
	"errors"
	"sync"
)

type MemoryDoctorRepository struct {
	doctors map[string]*model.Doctor
	mu      sync.RWMutex
}

func NewMemoryDoctorRepository() *MemoryDoctorRepository {
	return &MemoryDoctorRepository{
		doctors: make(map[string]*model.Doctor),
		mu:      sync.RWMutex{},
	}
}

func (r *MemoryDoctorRepository) Create(ctx context.Context, doctor *model.Doctor) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.doctors[doctor.ID] = doctor
	return nil
}

func (r *MemoryDoctorRepository) GetByID(ctx context.Context, id string) (*model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	doctor, exists := r.doctors[id]
	if !exists {
		return nil, errors.New("doctor not found")
	}
	return doctor, nil
}

func (r *MemoryDoctorRepository) GetAll(ctx context.Context) ([]*model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	doctors := make([]*model.Doctor, 0, len(r.doctors))
	for _, doctor := range r.doctors {
		doctors = append(doctors, doctor)
	}
	return doctors, nil
}

func (r *MemoryDoctorRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, doctor := range r.doctors {
		if doctor.Email == email {
			return true, nil
		}
	}
	return false, nil
}
