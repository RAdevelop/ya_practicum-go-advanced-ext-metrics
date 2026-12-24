package sender

import (
	"context"

	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/agent"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/logger"
	models "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/model"
)

// GRPCSender — отправитель метрик по gRPC.
type GRPCSender struct {
	grpcAgent *agent.GRPCAgent
	logApp    logger.Logger
}

func NewGRPC(grpcAgent *agent.GRPCAgent, logApp logger.Logger) *GRPCSender {
	return &GRPCSender{
		grpcAgent: grpcAgent,
		logApp:    logApp,
	}
}

// RunWorker — читает батчи из jobs и шлёт их на сервер по gRPC.
func (s *GRPCSender) RunWorker(ctx context.Context, id int, jobs <-chan []models.Metrics) {
	for {
		select {
		case <-ctx.Done():
			return
		case metrics, ok := <-jobs:
			if !ok {
				return
			}
			if err := s.grpcAgent.UpdateMetrics(ctx, metrics); err != nil {
				s.logApp.Error("GRPCSender.RunWorker", "worker", id, "err", err)
			}
		}
	}
}
