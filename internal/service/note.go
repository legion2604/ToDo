package service

import (
	"ToDo/internal/models"
	"ToDo/internal/repository"
)

type NoteService interface {
	AddNote(note models.NoteTitle, userId int) error
	DeleteNote(id int) error
	GetNotes(userId int) ([]models.Note, error)
	ComplatedNote(id int) error
}
type noteService struct {
	repo repository.NoteRepository
}

func NewNoteService(repo repository.NoteRepository) NoteService {
	return &noteService{repo: repo}
}

func (s *noteService) AddNote(note models.NoteTitle, userId int) error {
	err := s.repo.AddNote(note.Title, userId)
	if err != nil {
		return err
	}
	return nil
}
func (s noteService) DeleteNote(id int) error {
	err := s.repo.DeleteNote(id)
	if err != nil {
		return err
	}
	return nil
}
func (s noteService) GetNotes(userId int) ([]models.Note, error) {
	notes, err := s.repo.GetNotes(userId)
	if err != nil {
		return nil, err
	}
	return notes, nil
}
func (s noteService) ComplatedNote(id int) error {
	err := s.repo.ComplatedNote(id)
	if err != nil {
		return err
	}
	return nil
}
