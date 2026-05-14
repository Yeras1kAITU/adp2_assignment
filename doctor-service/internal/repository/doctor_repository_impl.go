package repository

import (
	"context"
	"database/sql"
	"errors"

	"doctor-service/internal/model"
)

type doctorRepositoryImpl struct {
	db *sql.DB
}

func NewDoctorRepository(db *sql.DB) DoctorRepository {
	return &doctorRepositoryImpl{db: db}
}

func (r *doctorRepositoryImpl) Create(ctx context.Context, doctor *model.Doctor) error {
	query := `
		INSERT INTO doctors (id, full_name, specialization, email, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, query,
		doctor.ID, doctor.FullName, doctor.Specialization,
		doctor.Email, doctor.CreatedAt, doctor.UpdatedAt,
	)
	return err
}

func (r *doctorRepositoryImpl) GetByID(ctx context.Context, id string) (*model.Doctor, error) {
	query := `
		SELECT id, full_name, specialization, email, created_at, updated_at
		FROM doctors WHERE id = $1
	`
	var doctor model.Doctor
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&doctor.ID, &doctor.FullName, &doctor.Specialization,
		&doctor.Email, &doctor.CreatedAt, &doctor.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("doctor not found")
		}
		return nil, err
	}
	return &doctor, nil
}

func (r *doctorRepositoryImpl) GetAll(ctx context.Context) ([]*model.Doctor, error) {
	query := `
		SELECT id, full_name, specialization, email, created_at, updated_at
		FROM doctors ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var doctors []*model.Doctor
	for rows.Next() {
		var doctor model.Doctor
		err := rows.Scan(
			&doctor.ID, &doctor.FullName, &doctor.Specialization,
			&doctor.Email, &doctor.CreatedAt, &doctor.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		doctors = append(doctors, &doctor)
	}
	return doctors, nil
}

func (r *doctorRepositoryImpl) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM doctors WHERE email = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, email).Scan(&exists)
	return exists, err
}
