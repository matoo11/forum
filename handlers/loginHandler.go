package handlers

import (
	"database/sql"
	md "forum/store/models"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	username := r.FormValue("username")
	passowrd := r.FormValue("password")

	db, err := sql.Open("sqlite3", "./store/forum.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	forumDB := &md.DBHandler{DB: db}

	if err = forumDB.SignIn(username, passowrd); err != nil {
		w.Write([]byte(err.Error()))
		return
	}

	w.Write([]byte(username))
}
