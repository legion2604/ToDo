package controller

import (
	"ToDo/internal/app/models"
	"ToDo/pkg/connectDB"
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetNoteToUSerId(c *gin.Context) {
	id, _ := c.Get("userId")
	var arr []models.GetNote
	row, err := connectDB.DB.Query("SELECT notes.id, notes.title, notes.note, notes.created_at FROM notes JOIN users ON notes.user_id=$1", id)
	if err != nil {
		c.JSON(200, gin.H{"Error": err.Error()})
		return
	}
	for row.Next() {
		var note models.GetNote
		err := row.Scan(&note.Id, &note.Title, &note.Note, &note.CreatedAt)
		if err != nil {
			c.JSON(200, gin.H{"Error": err.Error()})
			return
		}
		arr = append(arr, note)
	}
	c.JSON(200, gin.H{"data": arr})
}

func GetNoteToId(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var res models.GetNote
	row := connectDB.DB.QueryRow("SELECT id, title, note,created_at FROM notes WHERE id=$1", id)
	fmt.Println(id)
	if err := row.Scan(&res.Id, &res.Title, &res.Note, &res.CreatedAt); err != nil {
		c.JSON(200, gin.H{"Error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"data": res})
}
