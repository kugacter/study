package telemetry

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/jaeger"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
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
	// Register metrics only once here.
	// This prevents the "duplicate metrics collector registration" panic
	// if this package is imported multiple times or if main tries to register them again.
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

func InitTracer(url string, serviceName string, logger *slog.Logger) (*tracesdk.TracerProvider, error) {
	if url == "" {
		// default to common Jaeger collector HTTP endpoint
		url = "http://localhost:14268/api/traces"
	}
	exp, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(url)))
	if err != nil {
		logger.Error("Failed to create Jaeger exporter", "error", err)
		os.Exit(1)
	}

	tp := tracesdk.NewTracerProvider(
		tracesdk.WithBatcher(exp),
		tracesdk.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(serviceName),
		)),
	)
	otel.SetTracerProvider(tp)
	return tp, nil
}
