package local

import (
	"encoding/json"
	"log"
	"notes_utility/internal/model"
	"os"
	"time"
)

type Local struct {
	path string
}

func New(path string) *Local {
	return &Local{path: path}
}

func (l *Local) load() []*model.Note {
	data, err := os.ReadFile(l.path)
	if err != nil {
		return []*model.Note{}
	}

	var notes []*model.Note
	json.Unmarshal(data, &notes)

	return notes
}

func (l *Local) save(notes []*model.Note) {
	data, _ := json.MarshalIndent(notes, "", "  ")
	os.WriteFile(l.path, data, 0644)
}

func (l *Local) Add(title string, tag string) {
	notes := l.load()

	id := int32(len(notes) + 1)

	note := &model.Note{
		ID:        id,
		Title:     title,
		Tag:       tag,
		CreatedAt: time.Now().Unix(),
	}

	notes = append(notes, note)
	l.save(notes)

	log.Println("added id:", id)
}

func (l *Local) List() {
	notes := l.load()

	for _, n := range notes {
		log.Printf("%d %s [%s]\n", n.ID, n.Title, n.Tag)
	}
}