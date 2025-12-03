package main

import (
	"github.com/luiscadari/go-api-gin/database"
	"github.com/luiscadari/go-api-gin/models"
	"github.com/luiscadari/go-api-gin/routes"
)

func main() {
	database.ConnectDB()
	models.Students = []models.Student{
		{
			Name: "joao",
			CPF:  "123.345.678-09",
		},
		{
			Name: "maria",
			CPF:  "123.345.678-09",
		},
		{
			Name: "joaquim",
			CPF:  "123.345.678-09",
		},
	}
	routes.HandleRequests()
}
