package models

import (
	"database/sql"
	"fmt"
	"time"
)

type CommentLike struct {
	CommentLikeID   int
	CommentLike     bool
	PostID          int
	UserID          int
	CommentID       int
	CreatedByID     int
	CreationTime    time.Time
	LastUpdatedByID int
	LastUpdatedTime time.Time
	IsActive        int
}

func (dbHandler DBHandler) AddCommentLikeOrDislike(userID, postID, commentID int, like bool) error {
	currentTime := time.Now()
	formattedCurrentTime := currentTime.Format("2006-01-02 15:04:05")

	db, err := OpenDB()
	if err != nil {
		return fmt.Errorf("failed to open DB: %v", err)
	}
	defer db.Close()

	var commentLikeValue *bool

	statement := `SELECT Comment_Like FROM Comment_Likes WHERE User_ID = ? AND Post_ID = ? AND Comment_ID = ?`
	err = db.QueryRow(statement, userID, postID, commentID).Scan(&commentLikeValue)

	if err != nil {
		if err == sql.ErrNoRows {
			insertStatement := `INSERT INTO Comment_Likes 
								(Comment_Like, 
								User_ID, 
								Post_ID, 
								Comment_ID, 
								Created_By_ID, 
								Creation_Time, 
								Last_Updated_By_ID, 
								Last_Updated_Time) 
								VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
			_, err := db.Exec(insertStatement, like, userID, postID, commentID, userID, formattedCurrentTime, userID, formattedCurrentTime)
			if err != nil {
				return fmt.Errorf("failed to insert Comment_Like: %v", err)
			}
		} else {
			return fmt.Errorf("failed to query Comment_Likes: %v", err)
		}
	} else {
		if commentLikeValue == nil || *commentLikeValue != like {
			updateStatement := `UPDATE Comment_Likes SET 
								Comment_Like = ?,
								Last_Updated_By_ID = ?,
								Last_Updated_Time = ?
								WHERE User_ID = ? AND Post_ID = ? AND Comment_ID = ?`
			_, err := db.Exec(updateStatement, like, userID, formattedCurrentTime, userID, postID, commentID)
			if err != nil {
				return fmt.Errorf("failed to update Comment_Like: %v", err)
			}
		} else {
			updateStatement := `UPDATE Comment_Likes SET 
								Comment_Like = NULL, 
								Last_Updated_By_ID = ?, 
								Last_Updated_Time = ? 
								WHERE User_ID = ? AND Post_ID = ? AND Comment_ID = ?`
			_, err := db.Exec(updateStatement, userID, formattedCurrentTime, userID, postID, commentID)
			if err != nil {
				return fmt.Errorf("failed to reset Comment_Like: %v", err)
			}
		}
	}

	return nil
}

func (dbHandler DBHandler) AddCommentLike(userID, postID, commentID int) error {
	return dbHandler.AddCommentLikeOrDislike(userID, postID, commentID, true)
}

func (dbHandler DBHandler) AddCommentDislike(userID, postID, commentID int) error {
	return dbHandler.AddCommentLikeOrDislike(userID, postID, commentID, false)
}
