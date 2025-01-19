package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

func PostDislikeHandler(w http.ResponseWriter, r *http.Request) {
	postID := r.FormValue("postID")

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		http.Error(w, "invalid post ID", http.StatusBadRequest)
		return
	}

	if LoggedInUserID == 0 {
		http.Redirect(w, r, "/signin?error=postDislike", http.StatusFound)
		return
	}

	dbConn.AddPostDislike(LoggedInUserID, postIDInt)

	http.Redirect(w, r, "/home", http.StatusFound)
}
