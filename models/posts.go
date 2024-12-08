package models

import (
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

func (dbHandler DBHandler) CreatePost(post Post) error {
	statement := `INSERT INTO Posts 
		(
            Post_Text, 
            User_ID, 
            Image_ID, 
            Created_By_ID, 
            Creation_Time, 
            Last_Updated_By_ID, 
            Last_Updated_Time, 
        ) 
        VALUES (?, ?, ?, ?, ?, ?, ?)`

		formattedCurrentTime := time.Now().Format("2006-01-02 15:04:05")

	_, err := dbHandler.DB.Exec(
		statement,
		post.PostText,
		post.UserID,
		post.ImageID,
		post.CreatedByID,
		formattedCurrentTime,
		post.LastUpdatedByID,
		formattedCurrentTime,
	)
	if err != nil {
		return err
	}

	return nil
}

func (dbHandler DBHandler) CreatePostWithImage(post Post) error {
	// TODO: CreateImage Method
	statement := `INSERT INTO Posts 
		(
            Post_Text, 
            User_ID, 
            Image_ID, 
            Created_By_ID, 
            Creation_Time, 
            Last_Updated_By_ID, 
            Last_Updated_Time, 
        ) 
        VALUES (?, ?, ?, ?, ?, ?, ?)`

		formattedCurrentTime := time.Now().Format("2006-01-02 15:04:05")

	_, err := dbHandler.DB.Exec(
		statement,
		post.PostText,
		post.UserID,
		post.ImageID,
		post.CreatedByID,
		formattedCurrentTime,
		post.LastUpdatedByID,
		formattedCurrentTime,
	)
	if err != nil {
		return err
	}

	return nil
}
