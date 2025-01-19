package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

func CommentDislikeHandler(w http.ResponseWriter, r *http.Request) {
	postID := r.FormValue("postID")
	commentID := r.FormValue("commentID")

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		http.Error(w, "invalid post ID", http.StatusBadRequest)
		return
	}

	commentIDInt, err := strconv.Atoi(commentID)
	if err != nil {
		http.Error(w, "invalid comment ID", http.StatusBadRequest)
		return
	}

	if LoggedInUserID == 0 {
		http.Error(w, "sign in to dislike a comment", http.StatusInternalServerError)
		return
	}

	dbConn.AddCommentDislike(LoggedInUserID, postIDInt, commentIDInt)

	http.Redirect(w, r, "/home", http.StatusFound)
}
