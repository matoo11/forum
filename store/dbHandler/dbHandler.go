package dbHandler

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func OpenDB() error {
	dbFile := "forum.db"
	dbFilePath := "./store/dbHandler/forum.db"
	sqlCommandsFilePath := "./store/dbHandler/db.sql"
	var err error

	// Check if the database file exists and recreate it if it doesn't
	if FileExists(dbFile) {
		log.Printf("Database file %s already exists. Skipping recreation.\n", dbFile)
	} else {
		if err := ReCreateDB(sqlCommandsFilePath, dbFilePath); err != nil {
			return err
		}
	}

	DB, err = sql.Open("sqlite3", dbFilePath)
	if err != nil {
		return fmt.Errorf("failed to open DB: %v", err)
	}

	return nil
}

func ReCreateDB(sqlCommandsFilePath, dbFilePath string) error {
	sqlCommands, err := os.ReadFile(sqlCommandsFilePath)
	if err != nil {
		return fmt.Errorf("failed to read SQL file: %v", err)
	}

	DB, err := sql.Open("sqlite3", "./store/dbHandler/forum.db")
	if err != nil {
		return fmt.Errorf("failed to open DB: %v", err)
	}
	defer DB.Close()

	// Split SQL commands and Convert it to string
	commands := strings.Split(string(sqlCommands), ";")

	// Execute each SQL command
	for _, command := range commands {
		trimmedCommand := strings.TrimSpace(command)
		if trimmedCommand == "" {
			continue
		}
		if _, err := DB.Exec(trimmedCommand); err != nil {
			return fmt.Errorf("failed to execute SQL command: %s, error: %v", trimmedCommand, err)
		}
	}

	// if err = dbConn.CreateAdminUser(); err != nil {
	// 	return err
	// }

	log.Println("Database has been successfully re-created")
	return nil
}

// FileExists - Checks wether a file exits or not and makes sure that it is not a directory which has the same name
func FileExists(filename string) bool {
	info, err := os.Stat(filename)
	return err == nil && !info.IsDir()
}
