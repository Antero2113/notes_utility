package model

type Note struct {
	ID        int32
	Title     string
	Tag       string
	CreatedAt int64
	RemindAt  int64
}