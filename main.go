package main

import (
	"bookstore/database"
	"bookstore/models"
	"bookstore/routes"
)

func main() {
	database.Connect()

	// auto migration
	database.DB.AutoMigrate(&models.Book{}, &models.Category{})

	r := routes.SetupRouter()
	r.Run(":8080")
}
