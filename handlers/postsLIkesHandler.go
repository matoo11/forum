package handlers

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"forum/store/dbConn"
)

const (
	ActionLike    = "like"
	ActionDislike = "dislike"
)

func handlePostLikeOrDislike(w http.ResponseWriter, r *http.Request, action string) {
	

	userID,err:=strconv.Atoi(r.FormValue("userID"))
	if err!=nil {
		return
	}
	postID,err:=strconv.Atoi(r.FormValue("postID"))
	if err!=nil {
		return
	}

	var dbErr error
	switch action {
	case ActionLike:
		dbErr = dbConn.AddPostLike(userID, postID)
	case ActionDislike:
		dbErr = dbConn.AddPostDislike(userID, postID)
	default:
		http.Error(w, "Invalid action", http.StatusBadRequest)
		return
	}

	if dbErr != nil {
		http.Error(w, fmt.Sprintf("Error processing %s action: %v", action, dbErr), http.StatusInternalServerError)
		return
	}

	username, err := dbConn.GetUserFromPost(postID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error fetching username: %v", err), http.StatusInternalServerError)
		return
	}

	postContent, err := dbConn.GetPostTextByID(postID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error fetching post content: %v", err), http.StatusInternalServerError)
		return
	}

	path := "/postscomment?" + "postID=" + strconv.Itoa(postID) + "&" + "PostText=" + url.QueryEscape(postContent) + "&" + "Username=" + url.QueryEscape(username)
	http.Redirect(w, r, path, http.StatusFound)
}

func LikePostHandler(w http.ResponseWriter, r *http.Request) {
	handlePostLikeOrDislike(w, r, ActionLike)
}

func DislikePostHandler(w http.ResponseWriter, r *http.Request) {
	handlePostLikeOrDislike(w, r, ActionDislike)
}
