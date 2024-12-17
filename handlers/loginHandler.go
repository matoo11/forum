package handlers

import (
	"forum/store/dbConn"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		RenderTemplate(w, templates["login"], nil)
		return
	}

	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")

		if err := dbConn.SignIn(username, password); err != nil {
			http.Error(w, "Invalid username or password", http.StatusUnauthorized)
			return
		}

		data := struct {
			Username string
		}{
			Username: username,
		}

		RenderTemplate(w, templates["index"], data)
	} else {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
	}
}
