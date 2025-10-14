package models

type NoteTitle struct {
	Title string `json:"title"`
}

type Note struct {
	Id        int    `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}
