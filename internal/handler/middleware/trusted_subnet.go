package middleware

import (
	"net"
	"net/http"

	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/handler/appcontext"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/headers"
)

// TrustedSubnet проверяет, что IP из заголовка X-Real-IP входит
// в доверенную подсеть. Если подсеть не задана (пустая строка) —
// проверка пропускается.
func TrustedSubnet(appContext *appcontext.AppContext, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		subnet := appContext.Config.TrustedSubnet()
		if subnet == "" {
			next.ServeHTTP(w, r)
			return
		}

		ipStr := r.Header.Get(headers.RealIPHeader)
		if ipStr == "" {
			appContext.Logger.Error("missing X-Real-IP header")
			http.Error(w, "missing X-Real-IP header", http.StatusForbidden)
			return
		}

		ip := net.ParseIP(ipStr)
		if ip == nil {
			appContext.Logger.Error("invalid X-Real-IP header")
			http.Error(w, "invalid X-Real-IP header", http.StatusForbidden)
			return
		}

		_, cidr, err := net.ParseCIDR(subnet)
		if err != nil {
			// Конфиг должен был провалидироваться на старте.
			// Если сюда попали — не пропускаем запрос.
			appContext.Logger.Error("invalid trusted_subnet configuration", "error", err, "cidr", cidr, "subnet", subnet)
			http.Error(w, "invalid trusted_subnet configuration", http.StatusForbidden)
			return
		}

		if !cidr.Contains(ip) {
			appContext.Logger.Error("ip is not in trusted subnet", "cidr", cidr, "subnet", subnet, "ip", ip)
			http.Error(w, "IP is not in trusted subnet", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
