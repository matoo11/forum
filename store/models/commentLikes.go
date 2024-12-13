package models

import (
	"database/sql"
	"fmt"
	"log"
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

func (dbHandler DBHandler) AddCommentLike(commentLike CommentLike) error {
	var commentLikeValue bool
	statement := `SELECT Comment_Like 
              FROM Comment_Likes 
              WHERE User_ID = ? AND Post_ID = ? AND Comment_ID = ?`
	err := dbHandler.DB.QueryRow(statement,
		commentLike.UserID,
		commentLike.PostID,
		commentLike.CommentID,
	).Scan(&commentLikeValue)

	if err != nil {
		if err == sql.ErrNoRows {
			//! //FIXME : insert commentLike into the DB
			fmt.Println("No comment like found")
		} else {
			log.Fatal(err) // Handle other errors
		}
	} else {
		//! //FIXME : if nil or dislike --> like || like --> nil
		fmt.Printf("Comment Like value: %v\n", commentLikeValue)
	}

	// statement = `INSERT INTO Comment_Likes
	// 	(
	//         Comment_Text,
	//         Post_ID,
	//         Created_By_ID,
	//         Creation_Time,
	//         Last_Updated_By_ID,
	//         Last_Updated_Time,
	//     )
	//     VALUES (?, ?, ?, ?, ?, ?)`
	return nil
}

//TODO: Creat AddCommentDislike method
