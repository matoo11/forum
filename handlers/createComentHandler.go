package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

func CommentHandler(w http.ResponseWriter, r *http.Request) {
	comment := r.FormValue("textcomment")
	postID := r.FormValue("postID")

	if comment == "" {
		http.Error(w, "comment text cannot be empty", http.StatusBadRequest)
		return
	}

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		http.Error(w, "invalid post ID", http.StatusBadRequest)
		return
	}

	session, err := dbConn.GetSessionFromCookie(r)
	LoggedinUserID := session.UserID
	if err != nil {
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
