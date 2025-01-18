package dbHandler

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func OpenDB() error {
	var err error
	DB, err = sql.Open("sqlite3", "./store/dbHandler/forum.db")
	if err != nil {
		return fmt.Errorf("failed to open DB: %v", err)
	}
	return nil
}
