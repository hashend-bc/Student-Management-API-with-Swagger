package routes

import (
	"github.com/gin-gonic/gin"
	"student-api-swagger/handlers"
)

func SetupRoutes(router *gin.Engine) {

	router.POST("/students", handlers.AddStudent)
	router.GET("/students", handlers.GetStudents)
	router.GET("/students/:id", handlers.GetStudent)
	router.PUT("/students/:id", handlers.UpdateStudent)
	router.DELETE("/students/:id", handlers.DeleteStudent)

}