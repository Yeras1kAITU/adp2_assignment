package repository

import (
	"context"
	"database/sql"
	"errors"

	"appointment-service/internal/model"
)

type appointmentRepositoryImpl struct {
	db *sql.DB
}

func NewAppointmentRepository(db *sql.DB) AppointmentRepository {
	return &appointmentRepositoryImpl{db: db}
}

func (r *appointmentRepositoryImpl) Create(ctx context.Context, appointment *model.Appointment) error {
	query := `
		INSERT INTO appointments (id, title, description, doctor_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.ExecContext(ctx, query,
		appointment.ID, appointment.Title, appointment.Description,
		appointment.DoctorID, appointment.Status, appointment.CreatedAt, appointment.UpdatedAt,
	)
	return err
}

func (r *appointmentRepositoryImpl) GetByID(ctx context.Context, id string) (*model.Appointment, error) {
	query := `
		SELECT id, title, description, doctor_id, status, created_at, updated_at
		FROM appointments WHERE id = $1
	`
	var appointment model.Appointment
	var status string
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&appointment.ID, &appointment.Title, &appointment.Description,
		&appointment.DoctorID, &status, &appointment.CreatedAt, &appointment.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("appointment not found")
		}
		return nil, err
	}
	appointment.Status = model.Status(status)
	return &appointment, nil
}

func (r *appointmentRepositoryImpl) GetAll(ctx context.Context) ([]*model.Appointment, error) {
	query := `
		SELECT id, title, description, doctor_id, status, created_at, updated_at
		FROM appointments ORDER BY created_at DESC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var appointments []*model.Appointment
	for rows.Next() {
		var appointment model.Appointment
		var status string
		err := rows.Scan(
			&appointment.ID, &appointment.Title, &appointment.Description,
			&appointment.DoctorID, &status, &appointment.CreatedAt, &appointment.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		appointment.Status = model.Status(status)
		appointments = append(appointments, &appointment)
	}
	return appointments, nil
}

func (r *appointmentRepositoryImpl) Update(ctx context.Context, appointment *model.Appointment) error {
	query := `
		UPDATE appointments 
		SET title = $1, description = $2, doctor_id = $3, status = $4, updated_at = $5
		WHERE id = $6
	`
	_, err := r.db.ExecContext(ctx, query,
		appointment.Title, appointment.Description, appointment.DoctorID,
		appointment.Status, appointment.UpdatedAt, appointment.ID,
	)
	return err
}
