package main

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Open a connection to the SQLite database
	// If the database does not exist, it will be created.
	db, err := sql.Open("sqlite3", "./forum.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	forumDB := &ForumDB{db}

	user := User{
		UserName:    "john123",
		Password:    "securePass987",
		Email:       "john12@example.com",
		FirstName:   "John",
		LastName:    "Doe",
		DateOfBirth: time.Date(1990, 5, 14, 0, 0, 0, 0, time.UTC),
	}

	forumDB.CreateUser(user)

}
