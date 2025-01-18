package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"strconv"
)

type dataa struct {
	Comments    []dbConn.Comment
	Username    string
	PostText    string
	ID          int
	UserID      int
	PostCreator string
}

type errorData struct {
	ErrorStatus string
	ErrorMsg    string
}
// ===================================================================================
func ViewHandler(w http.ResponseWriter, r *http.Request) {
	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		renderErrorPage(w, "Internal Server Error", "Error retrieving session")
		return
	}
	LoggedinUserID := session.UserID

	id, err := strconv.Atoi(r.FormValue("postID"))
	if err != nil {
		renderErrorPage(w, "Bad Request", "Invalid post ID")
		return
	}

	username := r.FormValue("Username")
	postContent := r.FormValue("PostText")
	if postContent == "" {
		renderErrorPage(w, "Bad Request", "Post content not found")
		return
	}

	Allcomments, err := dbConn.GetCommentsByPostID(id)
	if err != nil {
		renderErrorPage(w, "Internal Server Error", "Error fetching comments")
		return
	}

	fetchedPostContent, err := dbConn.GetPostTextByID(id)
	if err != nil {
		renderErrorPage(w, "Internal Server Error", "Error fetching post content from database")
		return
	}
	ensure, ero := dbConn.GetUserFromPost(id)
	if ero != nil {
		renderErrorPage(w, "Internal Server Error", "Error fetching post content from database")
		return
	}
	if postContent != fetchedPostContent || ensure != username {
		renderErrorPage(w, "Bad Request", "Post content mismatch, please try again")
		return
	}

	data := dataa{
		Comments: Allcomments,
		Username: username,
		PostText: postContent,
		ID:       id,
		UserID:   LoggedinUserID,
	}
	RenderTemplate(w, "./web/templates/postcomments.html", data)
}
// ===================================================================================
func renderErrorPage(w http.ResponseWriter, status string, message string) {
	errorData := errorData{
		ErrorStatus: status,
		ErrorMsg:    message,
	}
	RenderTemplate(w, "./web/templates/error.html", errorData)
}
