package usecase_test

import (
	"context"
	"errors"
	"testing"

	memoryrepo "assignment1/internal/doctor/repository/memory"
	"assignment1/internal/doctor/usecase"
)

func TestCreateDoctorRejectsDuplicateEmail(t *testing.T) {
	t.Parallel()

	ids := stubIDGenerator{"doctor-1", "doctor-2"}
	service := usecase.NewService(memoryrepo.NewRepository(), &ids)
	ctx := context.Background()

	if _, err := service.Create(ctx, usecase.CreateInput{
		FullName: "Dr. Aisha Seitkali",
		Email:    "A.SEITKALI@clinic.kz",
	}); err != nil {
		t.Fatalf("first doctor creation failed: %v", err)
	}

	_, err := service.Create(ctx, usecase.CreateInput{
		FullName: "Dr. Aida Kuren",
		Email:    "a.seitkali@clinic.kz",
	})
	if !errors.Is(err, usecase.ErrDoctorEmailAlreadyExists) {
		t.Fatalf("expected duplicate email error, got %v", err)
	}
}

func TestCreateDoctorRequiresMandatoryFields(t *testing.T) {
	t.Parallel()

	ids := stubIDGenerator{"doctor-1"}
	service := usecase.NewService(memoryrepo.NewRepository(), &ids)

	_, err := service.Create(context.Background(), usecase.CreateInput{
		FullName: "",
		Email:    "",
	})

	var validationErr usecase.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected validation error, got %v", err)
	}

	if validationErr.Field != "full_name" {
		t.Fatalf("expected full_name validation, got %s", validationErr.Field)
	}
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
