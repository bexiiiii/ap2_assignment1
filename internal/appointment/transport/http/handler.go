package http

import (
	"context"
	"errors"
	nethttp "net/http"
	"time"

	"assignment1/internal/appointment/model"
	"assignment1/internal/appointment/usecase"
	"github.com/gin-gonic/gin"
)

type AppointmentUseCase interface {
	Create(ctx context.Context, input usecase.CreateInput) (model.Appointment, error)
	GetByID(ctx context.Context, id string) (model.Appointment, error)
	List(ctx context.Context) ([]model.Appointment, error)
	UpdateStatus(ctx context.Context, input usecase.UpdateStatusInput) (model.Appointment, error)
}

type Handler struct {
	usecase AppointmentUseCase
}

type createAppointmentRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	DoctorID    string `json:"doctor_id"`
}

type updateAppointmentStatusRequest struct {
	Status string `json:"status"`
}

type appointmentResponse struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DoctorID    string    `json:"doctor_id"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func NewHandler(uc AppointmentUseCase) *Handler {
	return &Handler{usecase: uc}
}

func (h *Handler) Register(router gin.IRouter) {
	router.POST("/appointments", h.create)
	router.GET("/appointments/:id", h.getByID)
	router.GET("/appointments", h.list)
	router.PATCH("/appointments/:id/status", h.updateStatus)
}

func (h *Handler) create(c *gin.Context) {
	var request createAppointmentRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, nethttp.StatusBadRequest, "invalid request body")
		return
	}

	appointment, err := h.usecase.Create(c.Request.Context(), usecase.CreateInput{
		Title:       request.Title,
		Description: request.Description,
		DoctorID:    request.DoctorID,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(nethttp.StatusCreated, toAppointmentResponse(appointment))
}

func (h *Handler) getByID(c *gin.Context) {
	appointment, err := h.usecase.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, toAppointmentResponse(appointment))
}

func (h *Handler) list(c *gin.Context) {
	appointments, err := h.usecase.List(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	response := make([]appointmentResponse, 0, len(appointments))
	for _, appointment := range appointments {
		response = append(response, toAppointmentResponse(appointment))
	}

	c.JSON(nethttp.StatusOK, response)
}

func (h *Handler) updateStatus(c *gin.Context) {
	var request updateAppointmentStatusRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, nethttp.StatusBadRequest, "invalid request body")
		return
	}

	appointment, err := h.usecase.UpdateStatus(c.Request.Context(), usecase.UpdateStatusInput{
		ID:     c.Param("id"),
		Status: request.Status,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, toAppointmentResponse(appointment))
}

func (h *Handler) handleError(c *gin.Context, err error) {
	var (
		validationErr usecase.ValidationError
		dependencyErr usecase.DependencyError
		transitionErr usecase.InvalidStatusTransitionError
	)

	switch {
	case errors.Is(err, usecase.ErrAppointmentNotFound):
		writeError(c, nethttp.StatusNotFound, err.Error())
	case errors.As(err, &validationErr):
		writeError(c, nethttp.StatusBadRequest, validationErr.Error())
	case errors.As(err, &transitionErr):
		writeError(c, nethttp.StatusConflict, transitionErr.Error())
	case errors.As(err, &dependencyErr):
		writeError(c, nethttp.StatusServiceUnavailable, "doctor service is unavailable, please try again later")
	default:
		writeError(c, nethttp.StatusInternalServerError, "internal server error")
	}
}

func toAppointmentResponse(appointment model.Appointment) appointmentResponse {
	return appointmentResponse{
		ID:          appointment.ID,
		Title:       appointment.Title,
		Description: appointment.Description,
		DoctorID:    appointment.DoctorID,
		Status:      string(appointment.Status),
		CreatedAt:   appointment.CreatedAt,
		UpdatedAt:   appointment.UpdatedAt,
	}
}

func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}
