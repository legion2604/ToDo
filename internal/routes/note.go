package routes

import (
	"ToDo/internal/controller"

	"github.com/gin-gonic/gin"
)

func RegisterNoteRoutes(c *gin.Engine, noteController controller.NoteController) {

	notes := c.Group("/note")
	{
		notes.POST("/", noteController.AddNote)
		notes.DELETE("/:id", noteController.DeleteNote)
		notes.GET("/", noteController.GetNotes)
		notes.PUT("/:id", noteController.ComplatedNote)
	}

}
