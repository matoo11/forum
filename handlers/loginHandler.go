package handlers

import (
	"forum/store/dbConn"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	passowrd := r.FormValue("password")

	if err := dbConn.SignIn(username, passowrd); err != nil {
		w.Write([]byte(err.Error()))
		return
	}

	w.Write([]byte(username))
}
