package grpc

import (
	"context"
	"encoding/json"

	pb "github.com/mohashari/asyioflow-engine/internal/api/grpc/pb"
	"github.com/mohashari/asyioflow-engine/internal/domain"
	"github.com/mohashari/asyioflow-engine/internal/engine"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedAysioFlowServiceServer
	engine *engine.Engine
}

func NewServer(e *engine.Engine) *Server {
	return &Server{engine: e}
}

func (s *Server) SubmitJob(ctx context.Context, req *pb.SubmitJobRequest) (*pb.JobResponse, error) {
	var payload map[string]any
	if req.GetPayloadJson() != "" {
		if err := json.Unmarshal([]byte(req.GetPayloadJson()), &payload); err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid payload JSON: %v", err)
		}
	}
	opts := engine.JobOptions{
		Priority:   domain.Priority(req.GetPriority()),
		MaxRetries: int(req.GetMaxRetries()),
	}
	job, err := s.engine.SubmitJob(ctx, req.GetType(), payload, opts)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, err.Error())
	}
	return jobToProto(job), nil
}

func (s *Server) GetJob(ctx context.Context, req *pb.GetJobRequest) (*pb.JobResponse, error) {
	job, err := s.engine.GetJob(ctx, req.GetId())
	if err == engine.ErrJobNotFound {
		return nil, status.Errorf(codes.NotFound, "job not found")
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	return jobToProto(job), nil
}

func (s *Server) CancelJob(ctx context.Context, req *pb.CancelJobRequest) (*pb.CancelJobResponse, error) {
	if err := s.engine.CancelJob(ctx, req.GetId()); err == engine.ErrJobNotFound {
		return nil, status.Errorf(codes.NotFound, "job not found")
	} else if err != nil {
		return nil, status.Errorf(codes.Internal, err.Error())
	}
	return &pb.CancelJobResponse{Success: true}, nil
}

func jobToProto(job *domain.Job) *pb.JobResponse {
	return &pb.JobResponse{
		Id:        job.ID,
		Type:      job.Type,
		Status:    string(job.Status),
		Attempts:  int32(job.Attempts),
		Error:     job.Error,
		CreatedAt: job.CreatedAt.String(),
	}
}
