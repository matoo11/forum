package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	var username string
	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		fmt.Println(err)
	} else {
		user, err := dbConn.GetUserByID(session.UserID)
		if err != nil {
			fmt.Println(err)
		}
		username = user.Username
	}
	data := struct {
		Username string
	}{
		Username: username,
	}
	if r.Method == http.MethodGet {
		RenderTemplate(w, "./web/templates/sayedhome.html", data)
		return
	}
	http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
}
