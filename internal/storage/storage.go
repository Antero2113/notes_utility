package storage

import "notes_utility/internal/model"

type Storage interface {
	Add(note *model.Note) (int32, error)
	List(tag string) ([]*model.Note, error)
	Delete(id int32) error
	UpdateReminder(id int32, remindAt int64) error
	Stats(period string) (string, error)
}