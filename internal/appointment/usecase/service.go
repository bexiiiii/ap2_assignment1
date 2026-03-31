package usecase

import (
	"context"
	"log"
	"strings"
	"time"

	"assignment1/internal/appointment/model"
)

type Repository interface {
	Create(ctx context.Context, appointment model.Appointment) error
	GetByID(ctx context.Context, id string) (model.Appointment, error)
	List(ctx context.Context) ([]model.Appointment, error)
	Update(ctx context.Context, appointment model.Appointment) error
}

type DoctorLookup interface {
	Exists(ctx context.Context, doctorID string) (bool, error)
}

type IDGenerator interface {
	NewID() string
}

type Service struct {
	repo    Repository
	doctors DoctorLookup
	ids     IDGenerator
	logger  *log.Logger
}

type CreateInput struct {
	Title       string
	Description string
	DoctorID    string
}

type UpdateStatusInput struct {
	ID     string
	Status string
}

func NewService(repo Repository, doctors DoctorLookup, ids IDGenerator, logger *log.Logger) *Service {
	if logger == nil {
		logger = log.Default()
	}

	return &Service{
		repo:    repo,
		doctors: doctors,
		ids:     ids,
		logger:  logger,
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (model.Appointment, error) {
	title := strings.TrimSpace(input.Title)
	description := strings.TrimSpace(input.Description)
	doctorID := strings.TrimSpace(input.DoctorID)

	switch {
	case title == "":
		return model.Appointment{}, ValidationError{Field: "title", Message: "is required"}
	case doctorID == "":
		return model.Appointment{}, ValidationError{Field: "doctor_id", Message: "is required"}
	}

	if err := s.ensureDoctorAvailable(ctx, doctorID, "create appointment"); err != nil {
		return model.Appointment{}, err
	}

	now := time.Now().UTC()

	appointment := model.Appointment{
		ID:          s.ids.NewID(),
		Title:       title,
		Description: description,
		DoctorID:    doctorID,
		Status:      model.StatusNew,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, appointment); err != nil {
		return model.Appointment{}, err
	}

	return appointment, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (model.Appointment, error) {
	return s.repo.GetByID(ctx, strings.TrimSpace(id))
}

func (s *Service) List(ctx context.Context) ([]model.Appointment, error) {
	return s.repo.List(ctx)
}

func (s *Service) UpdateStatus(ctx context.Context, input UpdateStatusInput) (model.Appointment, error) {
	appointment, err := s.repo.GetByID(ctx, strings.TrimSpace(input.ID))
	if err != nil {
		return model.Appointment{}, err
	}

	status, err := model.ParseStatus(input.Status)
	if err != nil {
		return model.Appointment{}, ValidationError{Field: "status", Message: "must be one of: new, in_progress, done"}
	}

	if err := s.ensureDoctorAvailable(ctx, appointment.DoctorID, "update appointment"); err != nil {
		return model.Appointment{}, err
	}

	if appointment.Status == model.StatusDone && status == model.StatusNew {
		return model.Appointment{}, InvalidStatusTransitionError{From: appointment.Status, To: status}
	}

	appointment.Status = status
	appointment.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, appointment); err != nil {
		return model.Appointment{}, err
	}

	return appointment, nil
}

func (s *Service) ensureDoctorAvailable(ctx context.Context, doctorID string, operation string) error {
	exists, err := s.doctors.Exists(ctx, doctorID)
	if err != nil {
		s.logger.Printf("doctor validation failed during %s: doctor_id=%s err=%v", operation, doctorID, err)
		return DependencyError{
			Service:   "doctor-service",
			Operation: operation,
			Err:       err,
		}
	}

	if !exists {
		return ValidationError{Field: "doctor_id", Message: "must reference an existing doctor"}
	}

	return nil
}
