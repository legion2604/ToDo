package controller

import (
	"ToDo/internal/models"
	"ToDo/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type NoteController interface {
	AddNote(cxt *gin.Context)
	DeleteNote(cxt *gin.Context)
	GetNotes(cxt *gin.Context)
	ComplatedNote(cxt *gin.Context)
}
type noteController struct {
	service service.NoteService
}

func NewNoteController(service service.NoteService) NoteController {
	return &noteController{service: service}
}

func (n noteController) AddNote(cxt *gin.Context) {
	var req models.NoteTitle
	userId := cxt.GetInt("userId")
	if err := cxt.ShouldBindJSON(&req); err != nil {
		cxt.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err := n.service.AddNote(req, userId)
	if err != nil {
		cxt.JSON(500, gin.H{"error": err.Error()})
		return
	}
	cxt.JSON(201, gin.H{"message": "note created"})
}

func (n noteController) DeleteNote(cxt *gin.Context) {
	id, _ := strconv.Atoi(cxt.Param("id"))
	err := n.service.DeleteNote(id)
	if err != nil {
		cxt.JSON(500, gin.H{"error": err.Error()})
		return
	}
	cxt.JSON(200, gin.H{"message": "note deleted"})
}

func (n noteController) GetNotes(cxt *gin.Context) {
	userId := cxt.GetInt("userId")
	notes, err := n.service.GetNotes(userId)
	if err != nil {
		cxt.JSON(500, gin.H{"error": err.Error()})
		return
	}
	cxt.JSON(200, notes)
}

func (n noteController) ComplatedNote(cxt *gin.Context) {
	id, _ := strconv.Atoi(cxt.Param("id"))
	err := n.service.ComplatedNote(id)
	if err != nil {
		cxt.JSON(500, gin.H{"error": err.Error()})
		return
	}
	cxt.JSON(200, gin.H{"message": "note complated status changed"})
}
