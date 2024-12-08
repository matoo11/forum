package main

import (
	"database/sql"
	"fmt"
	md "forum/models"
	"html/template"
	"log"
	"net/http"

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
	forumDB := &md.DBHandler{DB: db}

	// user := md.User{
	// 	UserName:    "john13",
	// 	Password:    "securePass97",
	// 	Email:       "john1@example.com",
	// 	FirstName:   "John",
	// 	LastName:    "Doe",
	// 	DateOfBirth: time.Date(1990, 5, 14, 0, 0, 0, 0, time.UTC),
	// }
	// forumDB.CreateUser(user)

	forumDB.SignIn("mohamedali5", "q1w2e3")
	// Start the server
	http.HandleFunc("/", signInHandler)
	http.HandleFunc("/sighin.css", cssHandler)
	fmt.Println("Starting server on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		tmpl, err := template.ParseFiles("sighin.html") // fixed typo (sighin -> signIn)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	} else {
		http.Error(w, "Page Not Found", http.StatusNotFound)
	}
}
func cssHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/css")
	http.ServeFile(w, r, "sighin.css")

}
