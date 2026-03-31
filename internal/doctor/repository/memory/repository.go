package memory

import (
	"context"
	"sort"
	"sync"

	"assignment1/internal/doctor/model"
	"assignment1/internal/doctor/usecase"
)

type Repository struct {
	mu      sync.RWMutex
	doctors map[string]model.Doctor
	emails  map[string]string
}

func NewRepository() *Repository {
	return &Repository{
		doctors: make(map[string]model.Doctor),
		emails:  make(map[string]string),
	}
}

func (r *Repository) Create(_ context.Context, doctor model.Doctor) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.emails[doctor.Email]; exists {
		return usecase.ErrDoctorEmailAlreadyExists
	}

	r.doctors[doctor.ID] = doctor
	r.emails[doctor.Email] = doctor.ID

	return nil
}

func (r *Repository) GetByID(_ context.Context, id string) (model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	doctor, exists := r.doctors[id]
	if !exists {
		return model.Doctor{}, usecase.ErrDoctorNotFound
	}

	return doctor, nil
}

func (r *Repository) List(_ context.Context) ([]model.Doctor, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	doctors := make([]model.Doctor, 0, len(r.doctors))
	for _, doctor := range r.doctors {
		doctors = append(doctors, doctor)
	}

	sort.Slice(doctors, func(i, j int) bool {
		return doctors[i].ID < doctors[j].ID
	})

	return doctors, nil
}

func (r *Repository) ExistsByEmail(_ context.Context, email string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.emails[email]
	return exists, nil
}
