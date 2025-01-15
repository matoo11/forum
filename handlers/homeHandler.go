package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"forum/store/dbHandler"
	"net/http"
)

var LoggedinUserID int
var AllPosts []dbConn.Post

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	var username string
	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		fmt.Println(err)
	} else {
		LoggedinUserID = session.UserID
		user, err := dbConn.GetUserByID(LoggedinUserID)
		if err != nil {
			fmt.Println(err)
		}
		username = user.Username
	}
	LoadPostsFromDB()
	fmt.Println(AllPosts)
	data := struct {
		Username string
		AllPosts []dbConn.Post
	}{
		Username: username,
		AllPosts: AllPosts,
	}
	if r.Method == http.MethodGet {
		RenderTemplate(w, templates["home"], data)
		return
	}
	http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
}

func LoadPostsFromDB() error {
	var posts []dbConn.Post
	rows, err := dbHandler.DB.Query("SELECT * FROM Posts WHERE Is_Active = 1")
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var post dbConn.Post
		if err := rows.Scan(&post.PostID, &post.PostText, &post.UserID, &post.ImageID, &post.CreatedByID, &post.CreationTime, &post.LastUpdatedByID, &post.LastUpdatedTime, &post.IsActive); err != nil {
			return err
		}
		posts = append(posts, post)
	}

	AllPosts = posts // Store posts in global variable

	return nil
}
