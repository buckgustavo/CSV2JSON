package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/user/csv-json-api/database"
	"github.com/user/csv-json-api/handlers"
)

func main() {
	port := getEnv("PORT", "8080")
	dbPath := getEnv("DB_PATH", "converter.db")

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	database, err := database.New(dbPath)
	if err != nil {
		logger.Error("falha ao inicializar banco", "err", err)
		os.Exit(1)
	}
	defer database.Close()
	logger.Info("banco inicializado", "path", dbPath)

	h := handlers.New(database)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/convert/csv-to-json", h.ConvertCSVToJSON)
	mux.HandleFunc("POST /api/convert/json-to-csv", h.ConvertJSONToCSV)
	mux.HandleFunc("GET    /api/history", h.ListHistory)
	mux.HandleFunc("DELETE /api/history", h.ClearHistory)
	mux.HandleFunc("GET    /api/history/{id}", h.GetConversion)
	mux.HandleFunc("DELETE /api/history/{id}", h.DeleteConversion)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status":"ok"}`)
	})

	handler := corsMiddleware(logMiddleware(logger, mux))

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("servidor iniciado", "addr", "http://localhost:"+port)
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			logger.Error("servidor encerrou inesperadamente", "err", err)
			os.Exit(1)
		}
	}()

	<-quit
	logger.Info("encerrando servidor...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("erro no shutdown", "err", err)
	}
	logger.Info("servidor encerrado")
}

func logMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.status,
			"duration", time.Since(start),
		)
	})
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
