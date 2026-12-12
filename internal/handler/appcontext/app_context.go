// Package appcontext - структура для хранения и использования сервисов приложения, которые могут быть нужны на разных слоях приложения.
package appcontext

import (
	"crypto/rsa"

	configServer "github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/config/server"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/logger"
)

type AppContext struct {
	Logger     logger.Logger
	Config     configServer.ConfigProvider
	PrivateKey *rsa.PrivateKey // nil — шифрование выключено
}
