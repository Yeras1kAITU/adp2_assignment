package http

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter(appointmentHandler *AppointmentHandler) *gin.Engine {
	router := gin.Default()

	appointmentGroup := router.Group("/appointments")
	{
		appointmentGroup.POST("", appointmentHandler.CreateAppointment)
		appointmentGroup.GET("/:id", appointmentHandler.GetAppointment)
		appointmentGroup.GET("", appointmentHandler.GetAllAppointments)
		appointmentGroup.PATCH("/:id/status", appointmentHandler.UpdateAppointmentStatus)
	}

	return router
}
