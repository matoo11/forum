package main

import (
	"database/sql"
	"fmt"
	"log"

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

	// Insert some data into the table
	insertSQL := `INSERT INTO users (name, email) VALUES (?, ?)`
	_, err = db.Exec(insertSQL, "Alice", "alice@example.com")
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(insertSQL, "Bob", "bob@example.com")
	if err != nil {
		log.Fatal(err)
	}

	// Query the database and fetch the results
	rows, err := db.Query("SELECT id, name, email FROM users")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	// Print the results of the query
	for rows.Next() {
		var id int
		var name, email string
		err := rows.Scan(&id, &name, &email)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("ID: %d, Name: %s, Email: %s\n", id, name, email)
	}

	// Check for any errors after iterating over the rows
	err = rows.Err()
	if err != nil {
		log.Fatal(err)
	}
}
