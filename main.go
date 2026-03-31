package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	appointmentapp "assignment1/internal/appointment/app"
	doctorapp "assignment1/internal/doctor/app"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	doctorServer := doctorapp.NewServer(doctorapp.Config{
		Address: envOrDefault("DOCTOR_SERVICE_ADDR", ":8081"),
		Logger:  logger,
	})

	appointmentServer := appointmentapp.NewServer(appointmentapp.Config{
		Address:              envOrDefault("APPOINTMENT_SERVICE_ADDR", ":8082"),
		DoctorServiceURL:     envOrDefault("DOCTOR_SERVICE_URL", "http://127.0.0.1:8081"),
		DoctorServiceTimeout: 2 * time.Second,
		Logger:               logger,
	})

	if err := runServers(logger, []namedServer{
		{name: "doctor-service", server: doctorServer},
		{name: "appointment-service", server: appointmentServer},
	}); err != nil {
		logger.Fatalf("application failed: %v", err)
	}
}

type namedServer struct {
	name   string
	server *http.Server
}

func runServers(logger *log.Logger, servers []namedServer) error {
	errCh := make(chan error, len(servers))

	for _, item := range servers {
		logger.Printf("%s listening on %s", item.name, item.server.Addr)

		go func(item namedServer) {
			if err := item.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errCh <- fmt.Errorf("%s: %w", item.name, err)
			}
		}(item)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case <-ctx.Done():
		logger.Println("shutdown signal received")
	case err := <-errCh:
		stop()
		if shutdownErr := shutdownServers(logger, servers); shutdownErr != nil {
			return errors.Join(err, shutdownErr)
		}
		return err
	}

	return shutdownServers(logger, servers)
}

func shutdownServers(logger *log.Logger, servers []namedServer) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var joined error

	for _, item := range servers {
		if err := item.server.Shutdown(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Printf("failed to shutdown %s: %v", item.name, err)
			joined = errors.Join(joined, fmt.Errorf("%s shutdown: %w", item.name, err))
		}
	}

	return joined
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
