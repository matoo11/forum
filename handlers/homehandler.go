package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(session.UserID)
	user, err := dbConn.GetUserByID(session.UserID)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(user.Username)
	data := struct {
		Username string
	}{
		Username: user.Username,
	}
	if r.Method == http.MethodGet {
		RenderTemplate(w, templates["home"], data)
		return
	}
	http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
}
