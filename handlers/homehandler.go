package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	seesion, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(seesion.UserID)
	user, err := dbConn.GetUserByID(seesion.UserID)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(user.Username)
	if r.Method == http.MethodGet {
		RenderTemplate(w, templates["home"], nil)
		return
	}
	http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
}
