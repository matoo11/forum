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

	session, err := dbConn.GetSessionFromCookie(r)
	LoggedinUserID := session.UserID
	if err != nil {
		http.Error(w, "sign in to write a comment", http.StatusInternalServerError)
		return
	}
	fmt.Println("Comment:", comment)
	fmt.Println("Post ID:", postIDInt)
	fmt.Println("User ID:", LoggedinUserID)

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
	usename, errrrr := dbConn.GetUserFromPost(postIDInt)
	if errrrr != nil {
		return
	}
	postcontent, errrrrrrr := dbConn.GetPostTextByID(postIDInt)
	if errrrrrrr != nil {
		return
	}
	//postscomment?postID=12&PostText=sarejtym&Username=mothman
	path := "/postscomment?" + "postID=" + r.FormValue("postID") + "&" + "PostText=" + postcontent + "&" + "Username=" + usename
	http.Redirect(w, r, path, http.StatusFound)
}
