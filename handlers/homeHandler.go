package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
)

type Data struct {
	Username string
	Posts []dbConn.Post
}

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
	if r.Method == http.MethodGet {
		PostsDetails := dbConn.GetPosts()
		data := Data {
			Username: username,
			Posts: PostsDetails,
		}
		RenderTemplate(w, "./web/templates/sayedhome.html", data)
		return
	}
	if r.Method == http.MethodPost {
		message := r.FormValue("post")
		fmt.Println(message)
		val := dbConn.Post{
			PostText: message,
			UserID: session.UserID,
		}
		dbConn.CreatePost(val)
		PostsDetails := dbConn.GetPosts()
		data := Data {
			Username: username,
			Posts: PostsDetails,
		}
		RenderTemplate(w, "./web/templates/sayedhome.html", data)
		return
	}
	http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
}
