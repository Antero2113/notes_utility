package storage

import (
	"encoding/json"
	"notes_utility/internal/model"
	"os"
	"time"
)

type JSONStorage struct {
	path string
}

func NewJSON(path string) *JSONStorage {
	return &JSONStorage{path: path}
}

func (s *JSONStorage) load() ([]*model.Note, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return []*model.Note{}, nil
	}

	var notes []*model.Note
	json.Unmarshal(data, &notes)

	return notes, nil
}

func (s *JSONStorage) save(notes []*model.Note) error {
	data, _ := json.MarshalIndent(notes, "", "  ")
	return os.WriteFile(s.path, data, 0644)
}

func (s *JSONStorage) Add(note *model.Note) (int32, error) {
	notes, _ := s.load()

	note.ID = int32(len(notes) + 1)
	note.CreatedAt = time.Now().Unix()

	notes = append(notes, note)
	s.save(notes)

	return note.ID, nil
}

func (s *JSONStorage) List(tag string) ([]*model.Note, error) {
	notes, _ := s.load()

	if tag == "" {
		return notes, nil
	}

	var res []*model.Note
	for _, n := range notes {
		if n.Tag == tag {
			res = append(res, n)
		}
	}

	return res, nil
}

func (s *JSONStorage) Delete(id int32) error {
	notes, _ := s.load()

	var res []*model.Note
	for _, n := range notes {
		if n.ID != id {
			res = append(res, n)
		}
	}

	return s.save(res)
}

func (s *JSONStorage) UpdateReminder(id int32, remindAt int64) error {
	notes, _ := s.load()

	for _, n := range notes {
		if n.ID == id {
			n.RemindAt = remindAt
		}
	}

	return s.save(notes)
}

func (s *JSONStorage) Stats(period string) (string, error) {
	return "local stats not implemented", nil
}