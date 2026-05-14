package http

import (
	"doctor-service/internal/model"
	"doctor-service/internal/usecase"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DoctorHandler struct {
	doctorUseCase *usecase.DoctorUseCase
}

func NewDoctorHandler(doctorUseCase *usecase.DoctorUseCase) *DoctorHandler {
	return &DoctorHandler{
		doctorUseCase: doctorUseCase,
	}
}

func (h *DoctorHandler) CreateDoctor(c *gin.Context) {
	var req model.CreateDoctorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	doctor, err := h.doctorUseCase.CreateDoctor(c.Request.Context(), &req)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "full_name is required" || err.Error() == "email is required" {
			status = http.StatusBadRequest
		} else if err.Error() == "email already exists" {
			status = http.StatusConflict
		}
		c.JSON(status, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, doctor)
}

func (h *DoctorHandler) GetDoctor(c *gin.Context) {
	id := c.Param("id")

	doctor, err := h.doctorUseCase.GetDoctor(c.Request.Context(), id)
	if err != nil {
		if err.Error() == "doctor not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, doctor)
}

func (h *DoctorHandler) GetAllDoctors(c *gin.Context) {
	doctors, err := h.doctorUseCase.GetAllDoctors(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, doctors)
}
