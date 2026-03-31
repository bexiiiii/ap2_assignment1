package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	appointmentapp "assignment1/internal/appointment/app"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	server := appointmentapp.NewServer(appointmentapp.Config{
		Address:              envOrDefault("APPOINTMENT_SERVICE_ADDR", ":8082"),
		DoctorServiceURL:     envOrDefault("DOCTOR_SERVICE_URL", "http://127.0.0.1:8081"),
		DoctorServiceTimeout: 2 * time.Second,
		Logger:               logger,
	})

	logger.Printf("appointment-service listening on %s", server.Addr)

	if err := runServer(server); err != nil {
		logger.Fatalf("appointment-service failed: %v", err)
	}
}

func runServer(server *http.Server) error {
	errCh := make(chan error, 1)

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case <-ctx.Done():
	case err := <-errCh:
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return server.Shutdown(shutdownCtx)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
