package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/luiscadari/go-api-gin/controllers"
)

func HandleRequests() {
	router := gin.Default()
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	router.GET("/students", controllers.GetStudents)
	router.GET("/students/:id", controllers.GetStudent)
	router.DELETE("/students/:id", controllers.DeleteStudent)
	router.PUT("/students", controllers.UpdateStudent)
	router.GET("/greetins/:name", controllers.Greetins)
	router.POST("students", controllers.PostStudent)
	router.Run()
}
