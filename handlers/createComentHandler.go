package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

func CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	comment := r.FormValue("textcomment")
	postID := r.FormValue("postID")

	if comment == "" {
		ErrorPage(w,http.StatusBadRequest)
		return
	}

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		ErrorPage(w,http.StatusBadRequest)
		return
	}

	if LoggedInUserID == 0 {
		http.Redirect(w, r, "/signin?error=createComment", http.StatusFound)
		return
	}

	newComment := dbConn.Comment{
		CommentText:     comment,
		PostID:          postIDInt,
		CreatedByID:     LoggedInUserID,
		LastUpdatedByID: LoggedInUserID,
	}

	err = dbConn.CreateComment(newComment)
	if err != nil {
		ErrorPage(w,http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/home", http.StatusFound)
}
