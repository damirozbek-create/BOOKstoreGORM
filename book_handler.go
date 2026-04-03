package handlers

import (
	"bookstore/database"
	"bookstore/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CREATE
func CreateBook(c *gin.Context) {
	var book models.Book
	c.BindJSON(&book)
	database.DB.Create(&book)
	c.JSON(http.StatusOK, book)
}

// GET ALL
func GetBooks(c *gin.Context) {
	var books []models.Book
	database.DB.Find(&books)
	c.JSON(http.StatusOK, books)
}

// GET BY ID
func GetBook(c *gin.Context) {
	var book models.Book
	id := c.Param("id")
	database.DB.First(&book, id)
	c.JSON(http.StatusOK, book)
}

// UPDATE
func UpdateBook(c *gin.Context) {
	var book models.Book
	id := c.Param("id")

	database.DB.First(&book, id)
	c.BindJSON(&book)
	database.DB.Save(&book)

	c.JSON(http.StatusOK, book)
}

// DELETE
func DeleteBook(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&models.Book{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
