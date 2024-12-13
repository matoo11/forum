package main

import (
	"database/sql"
	"fmt"
	handl "forum/handlers"
	"html/template"
	"log"
	"net/http"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var loadError error

var templates = map[string]string{
	"index": "./templates/index.html",
	"error": "./templates/error.html",
	"login": "./templates/login.html",
}

func main() {
	// Open a connection to the SQLite database
	// If the database does not exist, it will be created.
	db, err := sql.Open("sqlite3", "./forum.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	// forumDB := &md.DBHandler{DB: db}
	// forumDB.SignIn()

	// Start the server
	http.HandleFunc("/", Handler)
	http.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("templates/css"))))
	fmt.Println("Starting server on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func Handler(w http.ResponseWriter, r *http.Request) {
	if loadError != nil {
		ErrorPage(w, http.StatusInternalServerError)
		return
	}
	switch r.URL.Path {
	case "/":
		RenderTemplate(w, templates["login"], nil)
	case "/login":
		handl.LoginHandler(w, r)
	case "/signup":
		handl.RegisterHandler(w, r)
	default:
		ErrorPage(w, http.StatusNotFound)
	}
}

func ErrorPage(w http.ResponseWriter, status int) {
	_, err := os.Stat("./templates/error.html")
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(status)
	RenderTemplate(w, templates["error"], struct {
		ErrorStatus int
		ErrorMsg    string
	}{
		ErrorStatus: status,
		ErrorMsg:    http.StatusText(status),
	})
}

func RenderTemplate(w http.ResponseWriter, path string, data interface{}) {
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		ErrorPage(w, http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, data); err != nil {
		ErrorPage(w, http.StatusInternalServerError)
	}
}
