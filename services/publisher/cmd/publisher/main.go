package main

import (
    "log/slog"
    "net/http"
    "os"
    "strconv"
    "time"

    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
    httpRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "publisher_http_requests_total",
            Help: "Total de peticiones HTTP recibidas por el publisher.",
        },
        []string{"method", "path", "status"},
    )

    httpRequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "publisher_http_request_duration_seconds",
            Help:    "Duración de las peticiones HTTP en segundos.",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "path", "status"},
    )
)

func init() {
    prometheus.MustRegister(httpRequestsTotal)
    prometheus.MustRegister(httpRequestDuration)
}

type statusRecorder struct {
    http.ResponseWriter
    status int
}

func (rec *statusRecorder) WriteHeader(code int) {
    rec.status = code
    rec.ResponseWriter.WriteHeader(code)
}

func metricsMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

        next.ServeHTTP(rec, r)

        route := r.Pattern
        if route == "" {
            route = r.URL.Path
        }
        status := strconv.Itoa(rec.status)
        duration := time.Since(start).Seconds()

        httpRequestsTotal.WithLabelValues(r.Method, route, status).Inc()
        httpRequestDuration.WithLabelValues(r.Method, route, status).Observe(duration)
    })
}

func main() {
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    slog.SetDefault(logger)

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    srv := &http.Server{
        Addr:         ":" + port,
        Handler:      metricsMiddleware(newMux()),
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
    }

    slog.Info("iniciando servicio publisher", "port", port)
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        slog.Error("error en servidor HTTP", "error", err)
        os.Exit(1)
    }
}

func newMux() *http.ServeMux {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /healthz", handleHealthz)
    mux.Handle("GET /metrics", promhttp.Handler())
    return mux
}

func handleHealthz(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    _, _ = w.Write([]byte("ok"))
}
