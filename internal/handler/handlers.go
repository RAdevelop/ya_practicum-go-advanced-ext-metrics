// Package handler - обработчики запросов при выполнении запросов маршрутизации
package handler

import (
	"net/http"

	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/handler/appcontext"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/handler/middleware"
	"github.com/RAdevelop/ya_practicum-go-advanced-ext-metrics/internal/service"
)

type Handlers struct {
	MetricUpdate      http.Handler
	MetricUpdateBatch http.Handler
	MetricGet         http.Handler
	MetricList        http.Handler
	MetricStoragePing http.Handler
}

func New(metricManager service.MetricManagementAble, appContext *appcontext.AppContext) *Handlers {

	metric := NewMetric(metricManager, appContext)

	middlewares := []middleware.Middleware{
		middleware.WithLogging,
		middleware.TrustedSubnet, // ← первым: отсекаем недоверенных до всего остального
		middleware.SignCheck,     // HMAC по сырому телу (шифротексту)
		middleware.Decrypt,       // RSA-OAEP + AES-GCM → открытый gzip
		middleware.Decompression, // gzip → JSON
		middleware.SignAdd,
		middleware.Compression,
	}

	var metricUpdate = middleware.PipeLine(appContext, http.HandlerFunc(metric.Update), middlewares...)
	var metricUpdateBatch = middleware.PipeLine(appContext, http.HandlerFunc(metric.UpdateBatch), middlewares...)
	var metricGet = middleware.PipeLine(appContext, http.HandlerFunc(metric.Get), middlewares...)
	var metricList = middleware.PipeLine(appContext, http.HandlerFunc(metric.List), middlewares...)
	var metricStoragePing = middleware.PipeLine(appContext, http.HandlerFunc(metric.StoragePing), middlewares...)

	return &Handlers{
		MetricUpdate:      metricUpdate,
		MetricUpdateBatch: metricUpdateBatch,
		MetricGet:         metricGet,
		MetricList:        metricList,
		MetricStoragePing: metricStoragePing,
	}
}
