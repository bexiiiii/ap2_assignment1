package usecase

import (
	"context"
	"strings"

	"assignment1/internal/doctor/model"
)

type Repository interface {
	Create(ctx context.Context, doctor model.Doctor) error
	GetByID(ctx context.Context, id string) (model.Doctor, error)
	List(ctx context.Context) ([]model.Doctor, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

type IDGenerator interface {
	NewID() string
}

type Service struct {
	repo Repository
	ids  IDGenerator
}

type CreateInput struct {
	FullName       string
	Specialization string
	Email          string
}

func NewService(repo Repository, ids IDGenerator) *Service {
	return &Service{
		repo: repo,
		ids:  ids,
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (model.Doctor, error) {
	fullName := strings.TrimSpace(input.FullName)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	specialization := strings.TrimSpace(input.Specialization)

	switch {
	case fullName == "":
		return model.Doctor{}, ValidationError{Field: "full_name", Message: "is required"}
	case email == "":
		return model.Doctor{}, ValidationError{Field: "email", Message: "is required"}
	}

	exists, err := s.repo.ExistsByEmail(ctx, email)
	if err != nil {
		return model.Doctor{}, err
	}

	if exists {
		return model.Doctor{}, ErrDoctorEmailAlreadyExists
	}

	doctor := model.Doctor{
		ID:             s.ids.NewID(),
		FullName:       fullName,
		Specialization: specialization,
		Email:          email,
	}

	if err := s.repo.Create(ctx, doctor); err != nil {
		return model.Doctor{}, err
	}

	return doctor, nil
}

func (s *Service) GetByID(ctx context.Context, id string) (model.Doctor, error) {
	return s.repo.GetByID(ctx, strings.TrimSpace(id))
}

func (s *Service) List(ctx context.Context) ([]model.Doctor, error) {
	return s.repo.List(ctx)
}
