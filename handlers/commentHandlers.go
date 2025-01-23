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
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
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
		ErrorPage(w, http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/home", http.StatusFound)
}

func CommentLikeHandler(w http.ResponseWriter, r *http.Request) {
	postID := r.FormValue("postID")
	commentID := r.FormValue("commentID")

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	commentIDInt, err := strconv.Atoi(commentID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	if LoggedInUserID == 0 {
		http.Redirect(w, r, "/signin?error=commentLike", http.StatusFound)
		return
	}

	dbConn.AddCommentLike(LoggedInUserID, postIDInt, commentIDInt)

	http.Redirect(w, r, "/home", http.StatusFound)
}

func CommentDislikeHandler(w http.ResponseWriter, r *http.Request) {
	postID := r.FormValue("postID")
	commentID := r.FormValue("commentID")

	postIDInt, err := strconv.Atoi(postID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	commentIDInt, err := strconv.Atoi(commentID)
	if err != nil {
		ErrorPage(w, http.StatusBadRequest)
		return
	}

	if LoggedInUserID == 0 {
		http.Redirect(w, r, "/signin?error=commentDislike", http.StatusFound)
		return
	}

	dbConn.AddCommentDislike(LoggedInUserID, postIDInt, commentIDInt)

	http.Redirect(w, r, "/home", http.StatusFound)
}
