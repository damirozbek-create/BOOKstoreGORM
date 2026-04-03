package handlers

import (
	"bookstore/database"
	"bookstore/models"
	"encoding/json"
	"net/http"
)

func GetAuthors(w http.ResponseWriter, r *http.Request) {
	var authors []models.Author
	database.DB.Find(&authors)
	json.NewEncoder(w).Encode(authors)
}

func CreateAuthor(w http.ResponseWriter, r *http.Request) {
	var author models.Author

	if err := json.NewDecoder(r.Body).Decode(&author); err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	database.DB.Create(&author)
	json.NewEncoder(w).Encode(author)
}
