package main

import (
	"database/sql"
	"forum/server"
	"forum/store/models"
	"log"
)

var DB *sql.DB

func init() {
	var err error
	DB, err = models.OpenDB()
	if err != nil {
		log.Fatalf("failed to open DB: %v\n", err)
	}
	log.Println("Database connection established successfully.")
}

func main() {
	defer DB.Close()
	server.StartServer()
}
