package models

import (
	"log"
	"time"
)

type Post struct {
	PostID          int
	PostText        string
	UserID, ImageID int
	CreatedByID     int
	CreationTime    time.Time
	LastUpdatedByID int
	LastUpdatedTime time.Time
	IsActive        int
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
