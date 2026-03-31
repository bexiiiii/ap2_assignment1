package memory

import (
	"context"
	"sort"
	"sync"

	"assignment1/internal/appointment/model"
	"assignment1/internal/appointment/usecase"
)

type Repository struct {
	mu           sync.RWMutex
	appointments map[string]model.Appointment
}

func NewRepository() *Repository {
	return &Repository{
		appointments: make(map[string]model.Appointment),
	}
}

func (r *Repository) Create(_ context.Context, appointment model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.appointments[appointment.ID] = appointment
	return nil
}

func (r *Repository) GetByID(_ context.Context, id string) (model.Appointment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	appointment, exists := r.appointments[id]
	if !exists {
		return model.Appointment{}, usecase.ErrAppointmentNotFound
	}

	return appointment, nil
}

func (r *Repository) List(_ context.Context) ([]model.Appointment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	appointments := make([]model.Appointment, 0, len(r.appointments))
	for _, appointment := range r.appointments {
		appointments = append(appointments, appointment)
	}

	sort.Slice(appointments, func(i, j int) bool {
		return appointments[i].ID < appointments[j].ID
	})

	return appointments, nil
}

func (r *Repository) Update(_ context.Context, appointment model.Appointment) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.appointments[appointment.ID]; !exists {
		return usecase.ErrAppointmentNotFound
	}

	r.appointments[appointment.ID] = appointment
	return nil
}
