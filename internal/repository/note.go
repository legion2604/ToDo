package repository

import (
	"ToDo/internal/models"
	"database/sql"
)

type NoteRepository interface {
	AddNote(title string, userId int) error
	DeleteNote(id int) error
	GetNotes(userId int) ([]models.Note, error)
	ComplatedNote(id int) error
}

type noteRepository struct {
	db *sql.DB
}

func NewNoteRepository(db *sql.DB) NoteRepository {
	return &noteRepository{db: db}
}

func (n noteRepository) AddNote(title string, userId int) error {
	_, err := n.db.Query("INSERT INTO notes (title, user_id) VALUES ($1, $2)", title, userId)
	if err != nil {
		return err
	}
	return nil
}

func (n noteRepository) DeleteNote(id int) error {
	_, err := n.db.Exec("DELETE FROM notes WHERE id=$1", id)
	if err != nil {
		return err
	}
	return nil
}

func (n noteRepository) GetNotes(userId int) ([]models.Note, error) {
	var arr []models.Note
	row, err := n.db.Query("SELECT notes.id, notes.title, notes.completed FROM notes JOIN users ON notes.user_id=$1", userId)
	if err != nil {
		return nil, err
	}

	for row.Next() {
		var note models.Note
		err := row.Scan(&note.Id, &note.Title, &note.Completed)
		if err != nil {
			return nil, err
		}
		arr = append(arr, note)
	}
	return arr, nil
}

func (n noteRepository) ComplatedNote(id int) error {
	_, err := n.db.Exec("UPDATE notes SET completed=NOT completed WHERE id=$1", id)
	if err != nil {
		return err
	}
	return nil
}
