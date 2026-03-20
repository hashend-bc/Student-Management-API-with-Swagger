package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"student-api-swagger/cmds/models"
	"student-api-swagger/storage"
)

func AddStudent(c *gin.Context) {

	var student models.Student

	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
		return
	}

	if student.Name == "" || student.Email == "" || student.Course == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Missing required fields",
		})
		return
	}

	storage.Students[student.ID] = student

	c.JSON(http.StatusCreated, student)
}

func GetStudents(c *gin.Context) {

	var list []models.Student

	for _, student := range storage.Students {
		list = append(list, student)
	}

	c.JSON(http.StatusOK, list)
}

func GetStudent(c *gin.Context) {

	id := c.Param("id")

	student, exists := storage.Students[id]

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Student not found",
		})
		return
	}

	c.JSON(http.StatusOK, student)
}

func UpdateStudent(c *gin.Context) {

	id := c.Param("id")

	_, exists := storage.Students[id]

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Student not found",
		})
		return
	}

	var updated models.Student

	if err := c.ShouldBindJSON(&updated); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid body",
		})
		return
	}

	updated.ID = id

	storage.Students[id] = updated

	c.JSON(http.StatusOK, updated)
}

func DeleteStudent(c *gin.Context) {

	id := c.Param("id")

	_, exists := storage.Students[id]

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Student not found",
		})
		return
	}

	delete(storage.Students, id)

	c.JSON(http.StatusOK, gin.H{
		"message": "Student deleted",
	})
}