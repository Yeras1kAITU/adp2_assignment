package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"doctor-service/internal/cache"
	"doctor-service/internal/model"
)

type CachedDoctorRepository struct {
	repo  DoctorRepository
	cache cache.CacheRepository
	ttl   time.Duration
}

func NewCachedDoctorRepository(db *sql.DB, cache cache.CacheRepository, ttlSeconds int) *CachedDoctorRepository {
	return &CachedDoctorRepository{
		repo:  NewDoctorRepository(db),
		cache: cache,
		ttl:   time.Duration(ttlSeconds) * time.Second,
	}
}

func (r *CachedDoctorRepository) Create(ctx context.Context, doctor *model.Doctor) error {
	err := r.repo.Create(ctx, doctor)
	if err != nil {
		return err
	}

	// Invalidate list cache
	go r.cache.Delete(context.Background(), "doctors:list")

	return nil
}

func (r *CachedDoctorRepository) GetByID(ctx context.Context, id string) (*model.Doctor, error) {
	cacheKey := "doctor:" + id

	// Try cache
	cached, err := r.cache.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var doctor model.Doctor
		if err := json.Unmarshal([]byte(cached), &doctor); err == nil {
			return &doctor, nil
		}
	}

	// Cache miss - get from database
	doctor, err := r.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Store in cache (async, don't block)
	go func() {
		if data, err := json.Marshal(doctor); err == nil {
			r.cache.Set(context.Background(), cacheKey, string(data), r.ttl)
		}
	}()

	return doctor, nil
}

func (r *CachedDoctorRepository) GetAll(ctx context.Context) ([]*model.Doctor, error) {
	cacheKey := "doctors:list"

	// Try cache
	cached, err := r.cache.Get(ctx, cacheKey)
	if err == nil && cached != "" {
		var doctors []*model.Doctor
		if err := json.Unmarshal([]byte(cached), &doctors); err == nil {
			return doctors, nil
		}
	}

	// Cache miss - get from database
	doctors, err := r.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	// Store in cache (async)
	go func() {
		if data, err := json.Marshal(doctors); err == nil {
			r.cache.Set(context.Background(), cacheKey, string(data), r.ttl)
		}
	}()

	return doctors, nil
}

func (r *CachedDoctorRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	return r.repo.ExistsByEmail(ctx, email)
}
