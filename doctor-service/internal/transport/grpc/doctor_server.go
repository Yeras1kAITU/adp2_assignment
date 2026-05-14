package grpc

import (
	"context"
	"time"

	"doctor-service/internal/model"
	"doctor-service/internal/usecase"
	doctorpb "doctor-service/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type DoctorServer struct {
	doctorpb.UnimplementedDoctorServiceServer
	doctorUseCase *usecase.DoctorUseCase
}

func NewDoctorServer(doctorUseCase *usecase.DoctorUseCase) *DoctorServer {
	return &DoctorServer{
		doctorUseCase: doctorUseCase,
	}
}

func mapProtoToCreateRequest(req *doctorpb.CreateDoctorRequest) *model.CreateDoctorRequest {
	return &model.CreateDoctorRequest{
		FullName:       req.FullName,
		Specialization: req.Specialization,
		Email:          req.Email,
	}
}

func mapDoctorToProto(doctor *model.Doctor) *doctorpb.DoctorResponse {
	if doctor == nil {
		return nil
	}
	return &doctorpb.DoctorResponse{
		Id:             doctor.ID,
		FullName:       doctor.FullName,
		Specialization: doctor.Specialization,
		Email:          doctor.Email,
		CreatedAt:      doctor.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      doctor.UpdatedAt.Format(time.RFC3339),
	}
}

func mapDoctorsToProto(doctors []*model.Doctor) []*doctorpb.DoctorResponse {
	result := make([]*doctorpb.DoctorResponse, len(doctors))
	for i, d := range doctors {
		result[i] = mapDoctorToProto(d)
	}
	return result
}

func (s *DoctorServer) CreateDoctor(ctx context.Context, req *doctorpb.CreateDoctorRequest) (*doctorpb.DoctorResponse, error) {
	domainReq := mapProtoToCreateRequest(req)

	doctor, err := s.doctorUseCase.CreateDoctor(ctx, domainReq)
	if err != nil {
		switch err.Error() {
		case "full_name is required", "email is required":
			return nil, status.Error(codes.InvalidArgument, err.Error())
		case "email already exists":
			return nil, status.Error(codes.AlreadyExists, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return mapDoctorToProto(doctor), nil
}

func (s *DoctorServer) GetDoctor(ctx context.Context, req *doctorpb.GetDoctorRequest) (*doctorpb.DoctorResponse, error) {
	doctor, err := s.doctorUseCase.GetDoctor(ctx, req.Id)
	if err != nil {
		if err.Error() == "doctor not found" {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return mapDoctorToProto(doctor), nil
}

func (s *DoctorServer) ListDoctors(ctx context.Context, req *doctorpb.ListDoctorsRequest) (*doctorpb.ListDoctorsResponse, error) {
	doctors, err := s.doctorUseCase.GetAllDoctors(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &doctorpb.ListDoctorsResponse{
		Doctors: mapDoctorsToProto(doctors),
	}, nil
}
