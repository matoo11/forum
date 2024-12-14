package models

import (
	"database/sql"
	"fmt"
	"time"
)

type PostLike struct {
	PostLikeID      int
	PostLike        bool
	UserID          int
	PostID          int
	CreatedByID     int
	CreationTime    time.Time
	LastUpdatedByID int
	LastUpdatedTime time.Time
	IsActive        int
}

func (dbHandler DBHandler) AddPostLikeOrDislike(userID, postID int, like bool) error {

	currentTime := time.Now()
	formattedCurrentTime := currentTime.Format("2006-01-02 15:04:05")

	db, err := OpenDB()
	if err != nil {
		return fmt.Errorf("failed to open DB: %v", err)
	}
	defer db.Close()

	var postLikeValue *bool
	statement := `SELECT Post_Like FROM Post_Likes WHERE User_ID = ? AND Post_ID = ?`
	err = db.QueryRow(statement, userID, postID).Scan(&postLikeValue)

	if err != nil {
		if err == sql.ErrNoRows {
			insertStatement := `INSERT INTO Post_Likes 
								(Post_Like, 
								User_ID, 
								Post_ID, 
								Created_By_ID, 
								Creation_Time, 
								Last_Updated_By_ID, 
								Last_Updated_Time) 
								VALUES (?, ?, ?, ?, ?, ?, ?)`
			_, err := db.Exec(insertStatement, like, userID, postID, userID, formattedCurrentTime, userID, formattedCurrentTime)
			if err != nil {
				return fmt.Errorf("failed to insert Post_Like: %v", err)
			}
		} else {
			return fmt.Errorf("failed to query Post_Likes: %v", err)
		}
	} else {

		if postLikeValue == nil || *postLikeValue != like {
			updateStatement := `UPDATE Post_Likes SET 
								Post_Like = ?,
								Last_Updated_By_ID = ?,
								Last_Updated_Time = ?
								WHERE User_ID = ?`
			_, err := db.Exec(updateStatement, like, userID, formattedCurrentTime, userID)
			if err != nil {
				return fmt.Errorf("failed to update Post_Like: %v", err)
			}
		} else {

			updateStatement := `UPDATE Post_Likes SET 
								Post_Like = NULL, 
								Last_Updated_By_ID = ?, 
								Last_Updated_Time = ? 
								WHERE User_ID = ?`
			_, err := db.Exec(updateStatement, userID, formattedCurrentTime, userID)
			if err != nil {
				return fmt.Errorf("failed to reset Post_Like: %v", err)
			}
		}
	}

	return nil
}

func (dbHandler DBHandler) AddPostLike(userID, postID int) error {
	return dbHandler.AddPostLikeOrDislike(userID, postID, true)
}

func (dbHandler DBHandler) AddPostDislike(userID, postID int) error {
	return dbHandler.AddPostLikeOrDislike(userID, postID, false)
}
