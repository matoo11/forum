package models

import "time"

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

//TODO: Creat AddPostLike method

//TODO: Creat AddPostDislike method
