package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"appointment-service/internal/cache"
	"appointment-service/internal/model"
)

type cachedAppointmentRepository struct {
	repo  AppointmentRepository
	cache cache.CacheRepository
	ttl   time.Duration
}

func NewCachedAppointmentRepository(db *sql.DB, cache cache.CacheRepository, ttlSeconds int) AppointmentRepository {
	return &cachedAppointmentRepository{
		repo:  NewAppointmentRepository(db),
		cache: cache,
		ttl:   time.Duration(ttlSeconds) * time.Second,
	}
}

func (r *cachedAppointmentRepository) Create(ctx context.Context, appointment *model.Appointment) error {
	err := r.repo.Create(ctx, appointment)
	if err != nil {
		return err
	}

	go r.cache.Delete(context.Background(), "appointments:list")

	return nil
}

func (r *cachedAppointmentRepository) GetByID(ctx context.Context, id string) (*model.Appointment, error) {
	cacheKey := "appointment:" + id

	cached, err := r.cache.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var appointment model.Appointment
		if err := json.Unmarshal([]byte(cached), &appointment); err == nil {
			return &appointment, nil
		}
	}

	appointment, err := r.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	go func() {
		if data, err := json.Marshal(appointment); err == nil {
			r.cache.Set(context.Background(), cacheKey, string(data), r.ttl)
		}
	}()

	return appointment, nil
}

func (r *cachedAppointmentRepository) GetAll(ctx context.Context) ([]*model.Appointment, error) {
	cacheKey := "appointments:list"

	cached, err := r.cache.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var appointments []*model.Appointment
		if err := json.Unmarshal([]byte(cached), &appointments); err == nil {
			return appointments, nil
		}
	}

	appointments, err := r.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	go func() {
		if data, err := json.Marshal(appointments); err == nil {
			r.cache.Set(context.Background(), cacheKey, string(data), r.ttl)
		}
	}()

	return appointments, nil
}

func (r *cachedAppointmentRepository) Update(ctx context.Context, appointment *model.Appointment) error {
	err := r.repo.Update(ctx, appointment)
	if err != nil {
		return err
	}

	go func() {
		r.cache.Delete(context.Background(), "appointment:"+appointment.ID)
		r.cache.Delete(context.Background(), "appointments:list")
	}()

	return nil
}
