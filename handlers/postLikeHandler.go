package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

func PostLikeHandler(w http.ResponseWriter, r *http.Request) {
	postID := r.FormValue("postID")

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		http.Error(w, "invalid post ID", http.StatusBadRequest)
		return
	}
	session, err := dbConn.GetSessionFromCookie(r)

	if err != nil {
		http.Error(w, "sign in to like a post", http.StatusInternalServerError)
		return
	}

	dbConn.AddPostLike(session.UserID, postIDInt)

	http.Redirect(w, r, "/home", http.StatusFound)
}
