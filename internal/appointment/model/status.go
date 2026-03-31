package model

import (
	"errors"
	"strings"
)

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

var ErrInvalidStatus = errors.New("invalid appointment status")

func ParseStatus(value string) (Status, error) {
	status := Status(strings.TrimSpace(strings.ToLower(value)))

	switch status {
	case StatusNew, StatusInProgress, StatusDone:
		return status, nil
	default:
		return "", ErrInvalidStatus
	}
}
