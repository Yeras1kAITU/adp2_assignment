package http

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter(doctorHandler *DoctorHandler) *gin.Engine {
	router := gin.Default()

	doctorGroup := router.Group("/doctors")
	{
		doctorGroup.POST("", doctorHandler.CreateDoctor)
		doctorGroup.GET("/:id", doctorHandler.GetDoctor)
		doctorGroup.GET("", doctorHandler.GetAllDoctors)
	}

	return router
}
