package agent

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	configAgent "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/config/agent"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/headers"
	models "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/model"
	pb "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/proto/gen"
)

// GRPCAgent — gRPC-клиент агента для отправки метрик на сервер.
type GRPCAgent struct {
	client pb.MetricsClient
	conn   *grpc.ClientConn
	hostIP string
}

// NewGRPC — конструктор gRPC-агента.
// Создаёт соединение с сервером по адресу config.GRPCAddress().
func NewGRPC(config configAgent.ConfigProvider) (*GRPCAgent, error) {
	conn, err := grpc.NewClient(
		config.GRPCAddress(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &GRPCAgent{
		client: pb.NewMetricsClient(conn),
		conn:   conn,
		hostIP: localIP(),
	}, nil
}

// Close закрывает соединение с сервером.
func (a *GRPCAgent) Close() error {
	if a.conn != nil {
		return a.conn.Close()
	}
	return nil
}

// UpdateMetrics отправляет батч метрик на сервер через gRPC.
func (a *GRPCAgent) UpdateMetrics(ctx context.Context, metrics []models.Metrics) error {
	req := &pb.UpdateMetricsRequest{
		Metrics: make([]*pb.Metric, 0, len(metrics)),
	}
	for _, m := range metrics {
		pm, err := toProtoMetric(m)
		if err != nil {
			return err
		}
		req.Metrics = append(req.Metrics, pm)
	}

	if a.hostIP != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, headers.RealIPHeader, a.hostIP)
	}

	_, err := a.client.UpdateMetrics(ctx, req)
	return err
}

func toProtoMetric(m models.Metrics) (*pb.Metric, error) {
	switch m.MType {
	case models.Gauge:
		if m.Value == nil {
			return nil, fmt.Errorf("gauge metric %q: value is nil", m.ID)
		}
		return &pb.Metric{
			Id:    m.ID,
			Type:  pb.Metric_GAUGE,
			Value: *m.Value,
		}, nil
	case models.Counter:
		if m.Delta == nil {
			return nil, fmt.Errorf("counter metric %q: delta is nil", m.ID)
		}
		return &pb.Metric{
			Id:    m.ID,
			Type:  pb.Metric_COUNTER,
			Delta: *m.Delta,
		}, nil
	default:
		return nil, fmt.Errorf("unknown metric type %q for %q", m.MType, m.ID)
	}
}
