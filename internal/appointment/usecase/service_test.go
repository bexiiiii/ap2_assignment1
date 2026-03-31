package usecase_test

import (
	"context"
	"errors"
	"log"
	"testing"
	"time"

	"assignment1/internal/appointment/model"
	memoryrepo "assignment1/internal/appointment/repository/memory"
	"assignment1/internal/appointment/usecase"
)

func TestCreateAppointmentRequiresExistingDoctor(t *testing.T) {
	t.Parallel()

	service := usecase.NewService(
		memoryrepo.NewRepository(),
		stubDoctorLookup{exists: false},
		&stubIDGenerator{"appointment-1"},
		log.Default(),
	)

	_, err := service.Create(context.Background(), usecase.CreateInput{
		Title:    "Initial cardiac consultation",
		DoctorID: "doctor-404",
	})

	var validationErr usecase.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}

	if validationErr.Field != "doctor_id" {
		t.Fatalf("expected doctor_id validation, got %s", validationErr.Field)
	}
}

func TestUpdateStatusRejectsDoneToNewTransition(t *testing.T) {
	t.Parallel()

	repo := memoryrepo.NewRepository()
	service := usecase.NewService(
		repo,
		stubDoctorLookup{exists: true},
		&stubIDGenerator{"appointment-1"},
		log.Default(),
	)

	ctx := context.Background()
	if err := repo.Create(ctx, model.Appointment{
		ID:        "appointment-1",
		Title:     "Completed visit",
		DoctorID:  "doctor-1",
		Status:    model.StatusDone,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("seed appointment failed: %v", err)
	}

	_, err := service.UpdateStatus(ctx, usecase.UpdateStatusInput{
		ID:     "appointment-1",
		Status: "new",
	})

	var transitionErr usecase.InvalidStatusTransitionError
	if !errors.As(err, &transitionErr) {
		t.Fatalf("expected transition error, got %v", err)
	}
}

func TestUpdateStatusReturnsDependencyErrorWhenDoctorServiceFails(t *testing.T) {
	t.Parallel()

	repo := memoryrepo.NewRepository()
	service := usecase.NewService(
		repo,
		stubDoctorLookup{err: errors.New("dial tcp: connection refused")},
		&stubIDGenerator{"appointment-1"},
		log.Default(),
	)

	ctx := context.Background()
	if err := repo.Create(ctx, model.Appointment{
		ID:        "appointment-1",
		Title:     "Pending visit",
		DoctorID:  "doctor-1",
		Status:    model.StatusNew,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("seed appointment failed: %v", err)
	}

	_, err := service.UpdateStatus(ctx, usecase.UpdateStatusInput{
		ID:     "appointment-1",
		Status: "in_progress",
	})

	var dependencyErr usecase.DependencyError
	if !errors.As(err, &dependencyErr) {
		t.Fatalf("expected dependency error, got %v", err)
	}
}

type stubDoctorLookup struct {
	exists bool
	err    error
}

func (s stubDoctorLookup) Exists(context.Context, string) (bool, error) {
	if s.err != nil {
		return false, s.err
	}

	return s.exists, nil
}

type stubIDGenerator []string

func (g *stubIDGenerator) NewID() string {
	if len(*g) == 0 {
		return "generated-id"
	}

	id := (*g)[0]
	*g = (*g)[1:]
	return id
}
