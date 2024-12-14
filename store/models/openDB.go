package models

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

func OpenDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./store/forum.db")
	if err != nil {
		return nil, fmt.Errorf("failed to open DB: %v", err)
	}
	return db, nil
}
