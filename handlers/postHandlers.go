package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

func CreatePostHandler(w http.ResponseWriter, r *http.Request) {
	message := r.FormValue("post")
	categories := r.Form["category"]

	if message == "" {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	for _, category := range categories {
		if category == "" || category == "General" || category == "Sport" || category == "Gaming" {
			continue
		}
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	post := dbConn.Post{
		PostText: message,
		UserID:   LoggedInUserID,
	}
	dbConn.CreatePost(post, categories)
	http.Redirect(w, r, "/home", http.StatusFound)
}

func PostLikeHandler(w http.ResponseWriter, r *http.Request) {
	postID := r.FormValue("postID")

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	if LoggedInUserID == 0 {
		http.Redirect(w, r, "/signin?error=postLike", http.StatusFound)
		return
	}

	dbConn.AddPostLike(LoggedInUserID, postIDInt)

	http.Redirect(w, r, "/home", http.StatusFound)
}

func PostDislikeHandler(w http.ResponseWriter, r *http.Request) {
	postID := r.FormValue("postID")

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	if LoggedInUserID == 0 {
		http.Redirect(w, r, "/signin?error=postDislike", http.StatusFound)
		return
	}

	dbConn.AddPostDislike(LoggedInUserID, postIDInt)

	http.Redirect(w, r, "/home", http.StatusFound)
}
