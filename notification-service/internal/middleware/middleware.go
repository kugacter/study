package middleware

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel/trace"
)

var (
	// Prometheus metrics (registered in init)
	HttpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)
	HttpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)
)

func init() {
	prometheus.MustRegister(HttpRequestsTotal)
	prometheus.MustRegister(HttpRequestDuration)
}

// normalizePath attempts to reduce high-cardinality paths (UUIDs -> :id)
var uuidRegex = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

func normalizePath(p string) string {
	// Replace UUIDs with :id
	if uuidRegex.MatchString(p) {
		return uuidRegex.ReplaceAllString(p, ":id")
	}
	// common rewrite: remove multiple slashes
	p = strings.ReplaceAll(p, "//", "/")
	return p
}

// responseWriter captures status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// MetricsAndTracingMiddleware records Prometheus metrics and creates an OpenTelemetry span
func MetricsAndTracingMiddleware(tracer trace.Tracer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			// normalize path to avoid high-cardinality labels
			norm := normalizePath(r.URL.Path)

			// start a span named by method + normalized path
			ctx, span := tracer.Start(r.Context(), fmt.Sprintf("%s %s", r.Method, norm))
			defer span.End()

			next.ServeHTTP(ww, r.WithContext(ctx))

			dur := time.Since(start).Seconds()
			HttpRequestsTotal.WithLabelValues(r.Method, norm, strconv.Itoa(ww.statusCode)).Inc()
			HttpRequestDuration.WithLabelValues(r.Method, norm).Observe(dur)
		})
	}
}
