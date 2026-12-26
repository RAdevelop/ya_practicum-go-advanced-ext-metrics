package server

import (
	"context"
	"net"

	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/handler/appcontext"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/headers"
)

// TrustedSubnetInterceptor проверяет, что IP из metadata X-Real-IP
// входит в доверенную подсеть. Если подсеть не задана — пропускает.
func TrustedSubnetInterceptor(appContext *appcontext.AppContext) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if appContext.Config.TrustedSubnet() == "" {
			return handler(ctx, req)
		}

		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			appContext.Logger.Error("grpc metadata missing")
			return nil, status.Error(codes.PermissionDenied, "missing metadata")
		}

		ips := md.Get(headers.RealIPHeader)
		if len(ips) == 0 || ips[0] == "" {
			appContext.Logger.Error("grpc missing X-Real-IP metadata")
			return nil, status.Error(codes.PermissionDenied, "missing X-Real-IP metadata")
		}

		ip := net.ParseIP(ips[0])
		if ip == nil {
			appContext.Logger.Error("grpc invalid x-real-ip", "value", ips[0])
			return nil, status.Error(codes.PermissionDenied, "invalid X-Real-IP metadata")
		}

		_, cidr, err := net.ParseCIDR(appContext.Config.TrustedSubnet())
		if err != nil {
			appContext.Logger.Error("grpc invalid trusted_subnet", "subnet", appContext.Config.TrustedSubnet(), "err", err)
			return nil, status.Error(codes.PermissionDenied, "invalid trusted_subnet configuration")
		}

		if !cidr.Contains(ip) {
			appContext.Logger.Error("grpc ip not in trusted subnet", "ip", ip.String(), "cidr", cidr.String())
			return nil, status.Error(codes.PermissionDenied, "ip is not in trusted subnet")
		}

		return handler(ctx, req)
	}
}
