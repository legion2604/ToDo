package controller

import (
	"ToDo/internal/app/models"
	"ToDo/pkg/connectDB"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AddNote(c *gin.Context) {
	var note models.CreateNote
	userId, _ := c.Get("userId")
	if err := c.ShouldBindJSON(&note); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := connectDB.DB.Query("INSERT INTO notes (title, note, user_id) VALUES ($1, $2, $3)", note.Title, note.Note, userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"title": note.Title, "note": note.Note})
}
