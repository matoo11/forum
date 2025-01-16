package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

func ViewHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("postID"))
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}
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
	//NOT COMPLETED
	
}
