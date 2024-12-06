package models

import "log"

type Post struct {
	PostID          int
	PostText        string
	UserID, ImageID int
}

func (dbHandler DBHandler) CreatePost(post Post) {
	statement := "INSERT INTO Posts (Post_Text,User_ID) VALUES (?,?)"
	_, err := dbHandler.DB.Exec(statement, post.PostText, post.UserID)
	if err != nil {
		log.Fatal(err)
	}
}

func (dbHandler DBHandler) CreatePostWithImage(post Post) {
	// TO DO: CreateImage Method
	statement := "INSERT INTO Posts (Post_Text,User_ID, Image_ID) VALUES (?,?,?)"
	_, err := dbHandler.DB.Exec(statement, post.PostText, post.UserID, post.ImageID)
	if err != nil {
		log.Fatal(err)
	}
}
