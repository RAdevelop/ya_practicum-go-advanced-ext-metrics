package server

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/handler/appcontext"
	"google.golang.org/grpc"

	pb "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/proto/gen"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service"
)

// Run запускает gRPC-сервер и блокируется до отмены ctx или ошибки.
func Run(ctx context.Context, metricManager service.MetricManagementAble, appContext *appcontext.AppContext) error {
	lis, err := net.Listen("tcp", appContext.Config.GRPCAddress())
	if err != nil {
		return err
	}

	srv := grpc.NewServer(
		grpc.UnaryInterceptor(TrustedSubnetInterceptor(appContext)),
	)
	pb.RegisterMetricsServer(srv, NewMetricsServer(metricManager))

	errCh := make(chan error, 1)
	go func() {
		appContext.Logger.Info("gRPC server listening", "addr", appContext.Config.GRPCAddress())
		errCh <- srv.Serve(lis)
	}()

	select {
	case <-ctx.Done():
		appContext.Logger.Info("gRPC shutdown signal received")
		stopped := make(chan struct{})
		go func() {
			srv.GracefulStop()
			close(stopped)
		}()
		select {
		case <-stopped:
		case <-time.After(30 * time.Second):
			srv.Stop()
		}
		return nil
	case err = <-errCh:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			return err
		}
		return nil
	}
}
