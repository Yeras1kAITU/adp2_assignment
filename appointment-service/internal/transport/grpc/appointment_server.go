package grpc

import (
	"context"
	"strings"
	"time"

	"appointment-service/internal/model"
	"appointment-service/internal/usecase"
	appointmentpb "appointment-service/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AppointmentServer struct {
	appointmentpb.UnimplementedAppointmentServiceServer
	appointmentUseCase *usecase.AppointmentUseCase
}

func NewAppointmentServer(appointmentUseCase *usecase.AppointmentUseCase) *AppointmentServer {
	return &AppointmentServer{
		appointmentUseCase: appointmentUseCase,
	}
}

// Mapper functions
func mapProtoToCreateRequest(req *appointmentpb.CreateAppointmentRequest) *model.CreateAppointmentRequest {
	return &model.CreateAppointmentRequest{
		Title:       req.Title,
		Description: req.Description,
		DoctorID:    req.DoctorId,
	}
}

func mapProtoToUpdateRequest(req *appointmentpb.UpdateStatusRequest) (id, status string) {
	return req.Id, req.Status
}

func mapAppointmentToProto(appointment *model.Appointment) *appointmentpb.AppointmentResponse {
	if appointment == nil {
		return nil
	}
	return &appointmentpb.AppointmentResponse{
		Id:          appointment.ID,
		Title:       appointment.Title,
		Description: appointment.Description,
		DoctorId:    appointment.DoctorID,
		Status:      string(appointment.Status),
		CreatedAt:   appointment.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   appointment.UpdatedAt.Format(time.RFC3339),
	}
}

func mapAppointmentsToProto(appointments []*model.Appointment) []*appointmentpb.AppointmentResponse {
	result := make([]*appointmentpb.AppointmentResponse, len(appointments))
	for i, a := range appointments {
		result[i] = mapAppointmentToProto(a)
	}
	return result
}

// gRPC methods
func (s *AppointmentServer) CreateAppointment(ctx context.Context, req *appointmentpb.CreateAppointmentRequest) (*appointmentpb.AppointmentResponse, error) {
	domainReq := mapProtoToCreateRequest(req)

	appointment, err := s.appointmentUseCase.CreateAppointment(ctx, domainReq)
	if err != nil {
		errMsg := err.Error()
		switch {
		case strings.Contains(errMsg, "required"):
			return nil, status.Error(codes.InvalidArgument, errMsg)
		case strings.Contains(errMsg, "does not exist"):
			return nil, status.Error(codes.FailedPrecondition, errMsg)
		case strings.Contains(errMsg, "unavailable"):
			return nil, status.Error(codes.Unavailable, errMsg)
		default:
			return nil, status.Error(codes.Internal, errMsg)
		}
	}

	return mapAppointmentToProto(appointment), nil
}

func (s *AppointmentServer) GetAppointment(ctx context.Context, req *appointmentpb.GetAppointmentRequest) (*appointmentpb.AppointmentResponse, error) {
	appointment, err := s.appointmentUseCase.GetAppointment(ctx, req.Id)
	if err != nil {
		if err.Error() == "appointment not found" {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return mapAppointmentToProto(appointment), nil
}

func (s *AppointmentServer) ListAppointments(ctx context.Context, req *appointmentpb.ListAppointmentsRequest) (*appointmentpb.ListAppointmentsResponse, error) {
	appointments, err := s.appointmentUseCase.GetAllAppointments(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &appointmentpb.ListAppointmentsResponse{
		Appointments: mapAppointmentsToProto(appointments),
	}, nil
}

func (s *AppointmentServer) UpdateAppointmentStatus(ctx context.Context, req *appointmentpb.UpdateStatusRequest) (*appointmentpb.AppointmentResponse, error) {
	id, statusStr := mapProtoToUpdateRequest(req)

	appointment, err := s.appointmentUseCase.UpdateAppointmentStatus(ctx, id, statusStr)
	if err != nil {
		errMsg := err.Error()
		switch {
		case strings.Contains(errMsg, "invalid status"):
			return nil, status.Error(codes.InvalidArgument, errMsg)
		case errMsg == "appointment not found":
			return nil, status.Error(codes.NotFound, errMsg)
		case strings.Contains(errMsg, "cannot transition"):
			return nil, status.Error(codes.InvalidArgument, errMsg)
		default:
			return nil, status.Error(codes.Internal, errMsg)
		}
	}

	return mapAppointmentToProto(appointment), nil
}
