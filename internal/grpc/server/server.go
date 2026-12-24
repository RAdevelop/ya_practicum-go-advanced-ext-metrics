// Package server — gRPC-сервер для приёма метрик от агента.
package server

import (
	"context"
	"fmt"

	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/perrors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	models "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/model"
	pb "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/proto/gen"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service"
)

// MetricsServer реализует pb.MetricsServer.
type MetricsServer struct {
	pb.UnimplementedMetricsServer
	metricManager service.MetricManagementAble
}

func NewMetricsServer(metricManager service.MetricManagementAble) *MetricsServer {
	return &MetricsServer{metricManager: metricManager}
}

// UpdateMetrics принимает батч метрик и сохраняет их через metricManager.
func (s *MetricsServer) UpdateMetrics(ctx context.Context, req *pb.UpdateMetricsRequest) (*pb.UpdateMetricsResponse, error) {
	if req == nil || len(req.GetMetrics()) == 0 {
		return &pb.UpdateMetricsResponse{}, nil
	}

	metrics := make([]models.Metrics, 0, len(req.GetMetrics()))
	for _, m := range req.GetMetrics() {
		metric, err := convertMetric(m)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "metric %q: %v", m.GetId(), err)
		}
		metrics = append(metrics, metric)
	}

	if _, err := s.metricManager.MetricUpdateBatch(ctx, metrics); err != nil {
		return nil, status.Errorf(codes.Internal, "update metrics: %v", err)
	}

	return &pb.UpdateMetricsResponse{}, nil
}

func convertMetric(m *pb.Metric) (models.Metrics, error) {
	if m == nil {
		return models.Metrics{}, fmt.Errorf("%w", perrors.ErrMetricIsNil)
	}

	switch m.GetType() {
	case pb.Metric_GAUGE:
		return models.Metrics{ID: m.GetId(), MType: models.Gauge, Value: new(m.GetValue())}, nil
	case pb.Metric_COUNTER:
		return models.Metrics{ID: m.GetId(), MType: models.Counter, Delta: new(m.GetDelta())}, nil
	default:
		return models.Metrics{}, fmt.Errorf("%w, metric type: %v", perrors.ErrMetricUnknownType, m.GetType())
	}
}
