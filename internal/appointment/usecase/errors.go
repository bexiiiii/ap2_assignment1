package usecase

import (
	"errors"
	"fmt"

	"assignment1/internal/appointment/model"
)

var ErrAppointmentNotFound = errors.New("appointment not found")

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}

	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

type DependencyError struct {
	Service   string
	Operation string
	Err       error
}

func (e DependencyError) Error() string {
	if e.Operation == "" {
		return fmt.Sprintf("%s dependency failed", e.Service)
	}

	return fmt.Sprintf("%s dependency failed during %s: %v", e.Service, e.Operation, e.Err)
}

func (e DependencyError) Unwrap() error {
	return e.Err
}

type InvalidStatusTransitionError struct {
	From model.Status
	To   model.Status
}

func (e InvalidStatusTransitionError) Error() string {
	return fmt.Sprintf("status transition from %s to %s is not allowed", e.From, e.To)
}
