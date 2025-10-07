package models

import "time"

type CreateNote struct {
	Title string `json:"title"`
	Note  string `json:"note"`
}

type GetNote struct {
	Id        int       `json:"id"`
	Title     string    `json:"title"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}
