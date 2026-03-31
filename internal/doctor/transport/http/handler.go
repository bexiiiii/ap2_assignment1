package http

import (
	"context"
	"errors"
	nethttp "net/http"

	"assignment1/internal/doctor/model"
	"assignment1/internal/doctor/usecase"
	"github.com/gin-gonic/gin"
)

type DoctorUseCase interface {
	Create(ctx context.Context, input usecase.CreateInput) (model.Doctor, error)
	GetByID(ctx context.Context, id string) (model.Doctor, error)
	List(ctx context.Context) ([]model.Doctor, error)
}

type Handler struct {
	usecase DoctorUseCase
}

type createDoctorRequest struct {
	FullName       string `json:"full_name"`
	Specialization string `json:"specialization"`
	Email          string `json:"email"`
}

type doctorResponse struct {
	ID             string `json:"id"`
	FullName       string `json:"full_name"`
	Specialization string `json:"specialization"`
	Email          string `json:"email"`
}

func NewHandler(uc DoctorUseCase) *Handler {
	return &Handler{usecase: uc}
}

func (h *Handler) Register(router gin.IRouter) {
	router.POST("/doctors", h.create)
	router.GET("/doctors/:id", h.getByID)
	router.GET("/doctors", h.list)
}

func (h *Handler) create(c *gin.Context) {
	var request createDoctorRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, nethttp.StatusBadRequest, "invalid request body")
		return
	}

	doctor, err := h.usecase.Create(c.Request.Context(), usecase.CreateInput{
		FullName:       request.FullName,
		Specialization: request.Specialization,
		Email:          request.Email,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(nethttp.StatusCreated, toDoctorResponse(doctor))
}

func (h *Handler) getByID(c *gin.Context) {
	doctor, err := h.usecase.GetByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(nethttp.StatusOK, toDoctorResponse(doctor))
}

func (h *Handler) list(c *gin.Context) {
	doctors, err := h.usecase.List(c.Request.Context())
	if err != nil {
		h.handleError(c, err)
		return
	}

	response := make([]doctorResponse, 0, len(doctors))
	for _, doctor := range doctors {
		response = append(response, toDoctorResponse(doctor))
	}

	c.JSON(nethttp.StatusOK, response)
}

func (h *Handler) handleError(c *gin.Context, err error) {
	var validationErr usecase.ValidationError

	switch {
	case errors.Is(err, usecase.ErrDoctorNotFound):
		writeError(c, nethttp.StatusNotFound, err.Error())
	case errors.Is(err, usecase.ErrDoctorEmailAlreadyExists):
		writeError(c, nethttp.StatusConflict, err.Error())
	case errors.As(err, &validationErr):
		writeError(c, nethttp.StatusBadRequest, validationErr.Error())
	default:
		writeError(c, nethttp.StatusInternalServerError, "internal server error")
	}
}

func toDoctorResponse(doctor model.Doctor) doctorResponse {
	return doctorResponse{
		ID:             doctor.ID,
		FullName:       doctor.FullName,
		Specialization: doctor.Specialization,
		Email:          doctor.Email,
	}
}

func writeError(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}
