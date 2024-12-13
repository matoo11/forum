package models

import (
	"log"
	"time"
)

type Comment struct {
	CommentID       int
	CommentText     string
	PostID          int
	CreatedByID     int
	CreationTime    time.Time
	LastUpdatedByID int
	LastUpdatedTime time.Time
	IsActive        int
}

func (dbHandler DBHandler) CreateComment(comment Comment) error {
	statement := `INSERT INTO Comments 
		( 
            Comment_Text, 
            Post_ID, 
            Created_By_ID, 
            Creation_Time, 
            Last_Updated_By_ID, 
            Last_Updated_Time, 
        ) 
        VALUES (?, ?, ?, ?, ?, ?)`
	// formattedCurrentTime := time.Now().Format("2006-01-02 15:04:05")
	//! // FIXME: need to be taken from front-end

	_, err := dbHandler.DB.Exec(
		statement,
		comment.CommentText,
		comment.PostID,
		comment.CreatedByID,
		comment.CreationTime,
		comment.LastUpdatedByID,
		comment.LastUpdatedTime,
	)
	if err != nil {
		return err
	}
	return nil
}

func (dbHandler DBHandler) DeleteComment(comment Comment) error {
	//! // FIXME: check if the comment belongs to the logged-in user
	statement := `DELETE FROM Comments WHERE Comment_ID = ?`
	_, err := dbHandler.DB.Exec(statement, comment.CommentID)
	if err != nil {
		log.Fatal(err)
	}
	return nil
}

//===================================================================================

// TODO: Create a GetCommentsByPostID
//? This method retrieves all comments for a specific post
//* Parameter: postID - type int
//* Return: comments - type []Comment

//===================================================================================

// TODO: Create a GetCommentByID
//? This method retireves a specific comment by its ID
//* Parameter: commentID - type int
//* Return: comment - type Comment

//===================================================================================
