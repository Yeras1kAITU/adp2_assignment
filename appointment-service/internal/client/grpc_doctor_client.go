package client

import (
	"context"
	"time"

	doctorpb "doctor-service/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCDoctorClient struct {
	client  doctorpb.DoctorServiceClient
	timeout time.Duration
}

func NewGRPCDoctorClient(conn *grpc.ClientConn) *GRPCDoctorClient {
	return &GRPCDoctorClient{
		client:  doctorpb.NewDoctorServiceClient(conn),
		timeout: 5 * time.Second,
	}
}

func (c *GRPCDoctorClient) WithTimeout(timeout time.Duration) *GRPCDoctorClient {
	c.timeout = timeout
	return c
}

func (c *GRPCDoctorClient) VerifyDoctorExists(ctx context.Context, doctorID string) error {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req := &doctorpb.GetDoctorRequest{Id: doctorID}
	_, err := c.client.GetDoctor(ctxWithTimeout, req)
	if err != nil {
		if ctxWithTimeout.Err() == context.DeadlineExceeded {
			return status.Error(codes.DeadlineExceeded, "doctor service request timed out")
		}
		return err
	}
	return nil
}
