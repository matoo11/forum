package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

type dataa struct {
	Comments []dbConn.Comment
	Username string
	PostText string
	ID int
}

func ViewHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("postID"))
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}
	username := r.FormValue("Username")
	postContent := r.FormValue("PostText")
	if postContent == "" {
		http.Error(w, "Post content not found", http.StatusBadRequest)
		return
	}
	Allcomments, err := dbConn.GetCommentsByPostID(id)
	if err != nil {
		http.Error(w, "Error fetching comments", http.StatusInternalServerError)
		return
	}
	fmt.Println(id)
	fmt.Println(Allcomments)
	fmt.Println(username)
	data := dataa{
		Comments: Allcomments,
		Username: username,
		PostText: postContent,
		ID: id,
	}
	RenderTemplate(w, "./web/templates/postcomments.html", data)

}
