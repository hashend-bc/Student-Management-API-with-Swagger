package main

import (
	"github.com/gin-gonic/gin"
	"student-api-swagger/routes"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "student-api-swagger/docs"
)

// @title Student Management API
// @version 1.0
// @description Simple API for managing students
// @host localhost:8080
// @BasePath /
func main() {

	router := gin.Default()

	routes.SetupRoutes(router)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.Run(":8080")
}