package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

func CommentHandler(w http.ResponseWriter, r *http.Request) {
	comment := r.FormValue("textcomment")
	postID := r.FormValue("postID")

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	fmt.Println("Comment:", comment)
	fmt.Println("Post ID:", postIDInt)
	fmt.Println("User ID:", LoggedinUserID)
	if LoggedinUserID==0 {
		http.Error(w, "sign in to write a comment", http.StatusInternalServerError)
		return
	}
	newComment := dbConn.Comment{
		CommentText:     comment,
		PostID:          postIDInt,
		CreatedByID:     LoggedinUserID,
		LastUpdatedByID: LoggedinUserID,
	}

	err = dbConn.CreateComment(newComment)
	if err != nil {
		http.Error(w, "Error saving comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/home", http.StatusFound)
}
