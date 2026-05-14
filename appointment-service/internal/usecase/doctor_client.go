package usecase

import "context"

type DoctorClient interface {
	VerifyDoctorExists(ctx context.Context, doctorID string) error
}
