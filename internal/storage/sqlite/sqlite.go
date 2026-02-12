package sqlite

import (
	"awesomeProject1/internal/storage"
	"database/sql"
	"fmt"

	"github.com/mattn/go-sqlite3"
)

type Storage struct {
	db *sql.DB
}

func New(storagePath string) (*Storage, error) {
	const op = "storage.sqlite.New"

	db, err := sql.Open("sqlite3", storagePath)
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, op, err)
	}
	// URL - Большой юрл станицы
	// alias - короткая версия

	stmt, err := db.Prepare(`
	CREATE TABLE IF NOT EXISTS url (
	    id INTEGER PRIMARY KEY,
	    alias TEXT NOT NULL UNIQUE,
	    url TEXT NOT NULL); 
	CREATE INDEX IF NOT EXISTS url_idx ON url(alias);
	`)
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, op, err)
	}

	_, err = stmt.Exec()
	if err != nil {
		return nil, fmt.Errorf(`%s: %w`, op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) SaveURL(urlToSave string, alias string) (int64, error) {
	const op = "storage.sqlite.SaveURL"

	stmt, err := s.db.Prepare("INSERT INTO url (url, alias) VALUES (?, ?)")
	if err != nil {
		return 0, fmt.Errorf(`%s: %w`, op, err)
	}

	res, err := stmt.Exec(urlToSave, alias)
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return 0, fmt.Errorf(`%s: %w`, op, storage.ErrURLExists)
		}
	}

	id, err := res.LastInsertId()
	if err != nil {
		err = fmt.Errorf(`%s: fail to get last insert %w`, op, err)
	}
	return id, err

}
