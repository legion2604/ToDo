package controller

import (
	"ToDo/pkg/connectDB"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func DeleteNote(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	_, err := connectDB.DB.Exec("DELETE FROM notes WHERE id=$1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Note Deleted Successfully"})
}
