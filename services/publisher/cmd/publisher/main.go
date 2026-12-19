package main

import (
    "log/slog"
    "net/http"
    "os"
    "time"
)

func main() {
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    slog.SetDefault(logger)

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    srv := &http.Server{
        Addr:         ":" + port,
        Handler:      newMux(),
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
    return mux
}

func handleHealthz(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.WriteHeader(http.StatusOK)
    _, _ = w.Write([]byte("ok"))
}
