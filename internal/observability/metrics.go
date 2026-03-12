package observability

import (
    "sync"

    "github.com/prometheus/client_golang/prometheus"
)

var (
    registerOnce sync.Once

    HTTPRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests.",
        },
        []string{"method", "path", "status"},
    )

    HTTPRequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request duration in seconds.",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "path", "status"},
    )
)

func RegisterMetrics() {
    registerOnce.Do(func() {
        prometheus.MustRegister(HTTPRequestsTotal, HTTPRequestDuration)
    })
}
