package handlers

import (
	"bookstore/database"
	"bookstore/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CREATE
func CreateCategory(c *gin.Context) {
	var category models.Category
	c.BindJSON(&category)
	database.DB.Create(&category)
	c.JSON(http.StatusOK, category)
}

// GET ALL
func GetCategories(c *gin.Context) {
	var categories []models.Category
	database.DB.Find(&categories)
	c.JSON(http.StatusOK, categories)
}

// GET BY ID
func GetCategory(c *gin.Context) {
	var category models.Category
	id := c.Param("id")
	database.DB.First(&category, id)
	c.JSON(http.StatusOK, category)
}

// UPDATE
func UpdateCategory(c *gin.Context) {
	var category models.Category
	id := c.Param("id")

	database.DB.First(&category, id)
	c.BindJSON(&category)
	database.DB.Save(&category)

	c.JSON(http.StatusOK, category)
}

// DELETE
func DeleteCategory(c *gin.Context) {
	id := c.Param("id")
	database.DB.Delete(&models.Category{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}
