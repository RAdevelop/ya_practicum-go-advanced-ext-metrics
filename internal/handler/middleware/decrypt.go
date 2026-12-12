package middleware

import (
	"bytes"
	"io"
	"net/http"
	"strconv"

	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/crypto"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/handler/appcontext"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/headers"
)

// Decrypt расшифровывает тело запроса, если пришёл заголовок X-Encrypted.
// Должен идти после SignCheck (HMAC считается по шифротексту)
// и до Decompression (внутри шифротекста — gzip).
func Decrypt(appContext *appcontext.AppContext, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if appContext.PrivateKey == nil || r.Header.Get(headers.EncryptedHeader) != headers.EncryptedValue {
			next.ServeHTTP(w, r)
			return
		}

		// Ограничиваем размер, чтобы не принять гигабайты.
		r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			appContext.Logger.Error("decrypt: read body", "err", err)
			http.Error(w, "cannot read body", http.StatusBadRequest)
			return
		}
		_ = r.Body.Close()

		plain, err := crypto.Decrypt(appContext.PrivateKey, raw)
		if err != nil {
			appContext.Logger.Error("decrypt: failed", "err", err)
			http.Error(w, "cannot decrypt body", http.StatusBadRequest)
			return
		}

		r.Body = io.NopCloser(bytes.NewReader(plain))
		r.ContentLength = int64(len(plain))
		r.Header.Set("Content-Length", strconv.Itoa(len(plain)))
		// Внутри шифротекста всегда gzip (договорённость с агентом) —
		// выставляем Content-Encoding, чтобы Decompression сработал как обычно.
		r.Header.Set("Content-Encoding", "gzip")

		next.ServeHTTP(w, r)
	})
}
