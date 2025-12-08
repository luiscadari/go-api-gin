package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luiscadari/go-api-gin/database"
	"github.com/luiscadari/go-api-gin/models"
)

func GetStudents(c *gin.Context) {
	var students []models.Student
	database.DB.Find(&students)
	c.JSON(200, students)
}

func GetStudent(c *gin.Context) {
	id := c.Params.ByName("id")
	var student models.Student
	database.DB.First(&student, id)
	if student.ID == 0 {
		c.JSON(404, gin.H{
			"message": "student not found",
		})
	} else {
		c.JSON(200, student)
	}
}

func Greetins(c *gin.Context) {
	name := c.Params.ByName("name")
	c.JSON(200, gin.H{
		"message": "Hello " + name + "!",
	})
}

func PostStudent(c *gin.Context) {
	var student models.Student
	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	if err := models.Validate(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	database.DB.Create(&student)
	c.JSON(http.StatusOK, student)
}

func DeleteStudent(c *gin.Context) {
	var id = c.Params.ByName("id")
	var student models.Student
	database.DB.Delete(&student, id)
	c.JSON(200, gin.H{
		"message": "success",
		"id":      id,
	})
}

func UpdateStudent(c *gin.Context) {
	var student models.Student
	err := c.ShouldBindJSON(&student)
	if err != nil {
		c.JSON(502, gin.H{
			"message": "Invalid payload",
		})
		return
	}
	if err := models.Validate(&student); err != nil {
	c.JSON(http.StatusBadRequest, gin.H{
		"error": err.Error(),
	})
	return
	}
	database.DB.Save(&student)
	c.JSON(200, student)
}
