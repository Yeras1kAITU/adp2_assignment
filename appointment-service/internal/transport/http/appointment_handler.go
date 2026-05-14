package http

import (
	"appointment-service/internal/model"
	"appointment-service/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AppointmentHandler struct {
	appointmentUseCase *usecase.AppointmentUseCase
}

func NewAppointmentHandler(appointmentUseCase *usecase.AppointmentUseCase) *AppointmentHandler {
	return &AppointmentHandler{
		appointmentUseCase: appointmentUseCase,
	}
}

func (h *AppointmentHandler) CreateAppointment(c *gin.Context) {
	var req model.CreateAppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	appointment, err := h.appointmentUseCase.CreateAppointment(c.Request.Context(), &req)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "title is required" || err.Error() == "doctor_id is required" {
			status = http.StatusBadRequest
		} else if err.Error() == "doctor service unavailable" ||
			(len(err.Error()) > 0 && err.Error()[:7] == "doctor ") {
			status = http.StatusServiceUnavailable
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, appointment)
}

func (h *AppointmentHandler) GetAppointment(c *gin.Context) {
	id := c.Param("id")

	appointment, err := h.appointmentUseCase.GetAppointment(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "appointment not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, appointment)
}

func (h *AppointmentHandler) GetAllAppointments(c *gin.Context) {
	appointments, err := h.appointmentUseCase.GetAllAppointments(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, appointments)
}

func (h *AppointmentHandler) UpdateAppointmentStatus(c *gin.Context) {
	id := c.Param("id")

	var req model.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	appointment, err := h.appointmentUseCase.UpdateAppointmentStatus(c.Request.Context(), id, req.Status)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "invalid status. Must be one of: new, in_progress, done" {
			status = http.StatusBadRequest
		} else if err.Error() == "appointment not found" {
			status = http.StatusNotFound
		} else if err.Error() == "cannot transition from done back to another status" {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, appointment)
}
