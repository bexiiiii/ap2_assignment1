package usecase

import (
	"errors"
	"fmt"
)

var (
	ErrDoctorNotFound           = errors.New("doctor not found")
	ErrDoctorEmailAlreadyExists = errors.New("doctor email already exists")
)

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
