package storage

import (
	"database/sql"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"notes_utility/internal/model"
	"time"
)

type SQLiteStorage struct {
	db *sql.DB
}

func NewSQLite(path string) (*SQLiteStorage, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}

	query := `
	CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT,
		tag TEXT,
		created_at INTEGER,
		remind_at INTEGER
	);
	`

	_, err = db.Exec(query)
	if err != nil {
		return nil, err
	}

	return &SQLiteStorage{db: db}, nil
}

func (s *SQLiteStorage) Add(note *model.Note) (int32, error) {
	res, err := s.db.Exec(
		"INSERT INTO notes(title, tag, created_at, remind_at) VALUES(?, ?, ?, ?)",
		note.Title,
		note.Tag,
		note.CreatedAt,
		note.RemindAt,
	)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int32(id), nil
}

func (s *SQLiteStorage) List(tag string) ([]*model.Note, error) {
	var rows *sql.Rows
	var err error

	if tag == "" {
		rows, err = s.db.Query(
			"SELECT id, title, tag, created_at, remind_at FROM notes",
		)
	} else {
		rows, err = s.db.Query(
			"SELECT id, title, tag, created_at, remind_at FROM notes WHERE tag = ?",
			tag,
		)
	}

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var notes []*model.Note

	for rows.Next() {
		note := &model.Note{}

		err = rows.Scan(
			&note.ID,
			&note.Title,
			&note.Tag,
			&note.CreatedAt,
			&note.RemindAt,
		)
		if err != nil {
			return nil, err
		}

		notes = append(notes, note)
	}

	return notes, nil
}

func (s *SQLiteStorage) Delete(id int32) error {
	_, err := s.db.Exec("DELETE FROM notes WHERE id = ?", id)
	return err
}

func (s *SQLiteStorage) UpdateReminder(id int32, remindAt int64) error {
	_, err := s.db.Exec(
		"UPDATE notes SET remind_at = ? WHERE id = ?",
		remindAt,
		id,
	)

	return err
}

func (s *SQLiteStorage) Stats(period string) (string, error) {
	var since int64

	switch period {
	case "week":
		since = time.Now().AddDate(0, 0, -7).Unix()
	case "month":
		since = time.Now().AddDate(0, -1, 0).Unix()
	default:
		return "", fmt.Errorf("invalid period")
	}

	row := s.db.QueryRow(
		"SELECT COUNT(*) FROM notes WHERE created_at >= ?",
		since,
	)

	var count int

	err := row.Scan(&count)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("notes for %s: %d", period, count), nil
}