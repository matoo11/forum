package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"forum/store/dbConn"
)

//====================================================================
func handleLikeOrDislike(w http.ResponseWriter, r *http.Request, action string) {
	parseFormValue := func(key string) (int, error) {
		val := r.FormValue(key)
		if val == "" {
			return 0, fmt.Errorf("%s is required", key)
		}
		return strconv.Atoi(val)
	}

	userID, err := parseFormValue("userID")
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid user ID: %v", err), http.StatusBadRequest)
		return
	}

	postID, err := parseFormValue("postID")
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid post ID: %v", err), http.StatusBadRequest)
		return
	}

	commentID, err := parseFormValue("commentID")
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid comment ID: %v", err), http.StatusBadRequest)
		return
	}

	var dbErr error
	switch action {
	case "like":
		dbErr = dbConn.AddCommentLike(userID, postID, commentID)
	case "dislike":
		dbErr = dbConn.AddCommentDislike(userID, postID, commentID)
	default:
		http.Error(w, "Invalid action", http.StatusBadRequest)
		return
	}

	postIDInt, err := strconv.Atoi(r.FormValue("postID"))
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	if dbErr != nil {
		http.Error(w, fmt.Sprintf("Error processing %s action: %v", action, dbErr), http.StatusInternalServerError)
		return
	}

	usename, err := dbConn.GetUserFromPost(postIDInt)
	if err != nil {
		return
	}

	postcontent, err := dbConn.GetPostTextByID(postIDInt)
	if err != nil {
		return
	}

	path := "/postscomment?" + "postID=" + r.FormValue("postID") + "&" + "PostText=" + postcontent + "&" + "Username=" + usename
	http.Redirect(w, r, path, http.StatusFound)
}

//====================================================================
func LikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	handleLikeOrDislike(w, r, "like")
}

//====================================================================
func DislikeCommentHandler(w http.ResponseWriter, r *http.Request) {
	handleLikeOrDislike(w, r, "dislike")
}
