package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
)

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {

	postText := r.FormValue("post_text")
	fmt.Println(postText)
	fmt.Println(LoggedinUserID)
	newPost := dbConn.Post{
		PostText:        postText,
		UserID:          LoggedinUserID,
		ImageID:         1,
		CreatedByID:     LoggedinUserID,
		LastUpdatedByID: LoggedinUserID,
	}
	dbConn.CreatePost(newPost)
	http.Redirect(w, r, "/home", http.StatusFound)
}
