package dbConn

import (
	"database/sql"
	"fmt"
	"forum/store/dbHandler"
	"time"
)

type Data struct {
	Username       string
	DisplayedPosts []DisplayedPost
}

type DisplayedPost struct {
	PostID           int
	PosterUsername   string
	PostTime         time.Time
	PostText         string
	Categories       []string
	NumberOfLikes    int
	NumberOfDislikes int
	NumberOfComments int
	Comments         []DisplayedComment
	// PostLikes        []DisplayedPostLikes
	// CommentLikes     []DisplayedCommentLikes
}

type DisplayedComment struct {
	CommentID         int
	PostID            int
	CommenterUsername string
	CommentTime       time.Time
	CommentText       string
	NumberOfLikes     int
	NumberOfDislikes  int
}

// type DisplayedPostLikes struct {
// 	UserID   int
// 	PostID   int
// 	PostLike *bool
// }

// type DisplayedCommentLikes struct {
// 	UserID      int
// 	CommentID   int
// 	CommentLike *bool
// }

func RetrieveAllDataForDisplay() ([]DisplayedPost, error) {
	var displayedPosts []DisplayedPost
	statement := `SELECT * FROM Posts WHERE Is_Active = 1 ORDER BY Creation_Time DESC`
	data, err := dbHandler.DB.Query(statement)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	for data.Next() {
		var post Post
		err := data.Scan(
			&post.PostID,
			&post.PostText,
			&post.UserID,
			&post.ImageID,
			&post.CreatedByID,
			&post.CreationTime,
			&post.LastUpdatedByID,
			&post.LastUpdatedTime,
			&post.IsActive)
		if err != nil {
			return nil, err
		}
		poster, err := GetUserByID(post.UserID)
		if err != nil {
			return nil, err
		}
		var newDisplayedPost DisplayedPost
		newDisplayedPost.PosterUsername = poster.Username
		newDisplayedPost.PostID = post.PostID
		newDisplayedPost.PostTime = post.CreationTime
		newDisplayedPost.PostText = post.PostText
		categories, err := GetCategoriesByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.Categories = categories
		numberOfLikes, err := PostLikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfLikes = numberOfLikes

		numberOfDislikes, err := PostDislikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfDislikes = numberOfDislikes

		numberOfComments, err := PostCommentsCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfComments = numberOfComments

		comments, err := GetCommentsByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		var displayCommnets []DisplayedComment
		for _, comment := range comments {
			commenter, err := GetUserByID(comment.CreatedByID)
			if err != nil {
				return nil, err
			}
			var newDisplayedComment DisplayedComment
			newDisplayedComment.CommentID = comment.CommentID
			newDisplayedComment.PostID = comment.PostID
			newDisplayedComment.CommenterUsername = commenter.Username
			newDisplayedComment.CommentText = comment.CommentText
			newDisplayedComment.CommentTime = comment.CreationTime

			numberOfLikes, err := CommentLikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfLikes = numberOfLikes

			numberOfDislikes, err := CommentDislikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfDislikes = numberOfDislikes

			displayCommnets = append(displayCommnets, newDisplayedComment)
		}

		newDisplayedPost.Comments = displayCommnets
		displayedPosts = append(displayedPosts, newDisplayedPost)
	}
	if err := data.Err(); err != nil {
		return nil, err
	}

	return displayedPosts, nil
}

func RetrieveAllDataForDisplayByCategory(category string) ([]DisplayedPost, error) {
	var displayedPosts []DisplayedPost
	categoryID, err := GetCategoryIDFromCategoryText(category)
	if err != nil {
		return nil, err
	}
	statement := `SELECT Posts.*
					FROM Posts
					JOIN Post_Categories ON Post_Categories.Post_ID = Posts.Post_ID
					WHERE Post_Categories.Category_ID = ?
					AND Posts.Is_Active = 1
					AND Post_Categories.Is_Active = 1
					ORDER BY Posts.Creation_Time DESC;`
	data, err := dbHandler.DB.Query(statement, categoryID)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	for data.Next() {
		var post Post
		err := data.Scan(
			&post.PostID,
			&post.PostText,
			&post.UserID,
			&post.ImageID,
			&post.CreatedByID,
			&post.CreationTime,
			&post.LastUpdatedByID,
			&post.LastUpdatedTime,
			&post.IsActive)
		if err != nil {
			return nil, err
		}
		poster, err := GetUserByID(post.UserID)
		if err != nil {
			return nil, err
		}
		var newDisplayedPost DisplayedPost
		newDisplayedPost.PosterUsername = poster.Username
		newDisplayedPost.PostID = post.PostID
		newDisplayedPost.PostTime = post.CreationTime
		newDisplayedPost.PostText = post.PostText
		categories, err := GetCategoriesByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.Categories = categories
		numberOfLikes, err := PostLikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfLikes = numberOfLikes

		numberOfDislikes, err := PostDislikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfDislikes = numberOfDislikes
		comments, err := GetCommentsByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		var displayCommnets []DisplayedComment
		for _, comment := range comments {
			commenter, err := GetUserByID(comment.CreatedByID)
			if err != nil {
				return nil, err
			}
			var newDisplayedComment DisplayedComment
			newDisplayedComment.CommentID = comment.CommentID
			newDisplayedComment.PostID = comment.PostID
			newDisplayedComment.CommenterUsername = commenter.Username
			newDisplayedComment.CommentText = comment.CommentText
			newDisplayedComment.CommentTime = comment.CreationTime

			numberOfLikes, err := CommentLikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfLikes = numberOfLikes

			numberOfDislikes, err := CommentDislikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfDislikes = numberOfDislikes

			displayCommnets = append(displayCommnets, newDisplayedComment)
		}

		newDisplayedPost.Comments = displayCommnets
		displayedPosts = append(displayedPosts, newDisplayedPost)
	}
	if err := data.Err(); err != nil {
		return nil, err
	}

	return displayedPosts, nil
}

func RetrieveAllDataForDisplayByUserID(userID int) ([]DisplayedPost, error) {
	var displayedPosts []DisplayedPost
	statement := `SELECT *
					FROM Posts
					WHERE Is_Active = 1
					AND User_ID = ?
					ORDER BY Posts.Creation_Time DESC;`
	data, err := dbHandler.DB.Query(statement, userID)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	for data.Next() {
		var post Post
		err := data.Scan(
			&post.PostID,
			&post.PostText,
			&post.UserID,
			&post.ImageID,
			&post.CreatedByID,
			&post.CreationTime,
			&post.LastUpdatedByID,
			&post.LastUpdatedTime,
			&post.IsActive)
		if err != nil {
			return nil, err
		}
		poster, err := GetUserByID(post.UserID)
		if err != nil {
			return nil, err
		}
		var newDisplayedPost DisplayedPost
		newDisplayedPost.PosterUsername = poster.Username
		newDisplayedPost.PostID = post.PostID
		newDisplayedPost.PostTime = post.CreationTime
		newDisplayedPost.PostText = post.PostText
		categories, err := GetCategoriesByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.Categories = categories
		numberOfLikes, err := PostLikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfLikes = numberOfLikes

		numberOfDislikes, err := PostDislikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfDislikes = numberOfDislikes
		comments, err := GetCommentsByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		var displayCommnets []DisplayedComment
		for _, comment := range comments {
			commenter, err := GetUserByID(comment.CreatedByID)
			if err != nil {
				return nil, err
			}
			var newDisplayedComment DisplayedComment
			newDisplayedComment.CommentID = comment.CommentID
			newDisplayedComment.PostID = comment.PostID
			newDisplayedComment.CommenterUsername = commenter.Username
			newDisplayedComment.CommentText = comment.CommentText
			newDisplayedComment.CommentTime = comment.CreationTime

			numberOfLikes, err := CommentLikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfLikes = numberOfLikes

			numberOfDislikes, err := CommentDislikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfDislikes = numberOfDislikes

			displayCommnets = append(displayCommnets, newDisplayedComment)
		}

		newDisplayedPost.Comments = displayCommnets
		displayedPosts = append(displayedPosts, newDisplayedPost)
	}
	if err := data.Err(); err != nil {
		return nil, err
	}

	return displayedPosts, nil
}

func RetrieveAllDataForDisplayByLikedPost(userID int) ([]DisplayedPost, error) {
	var displayedPosts []DisplayedPost
	statement := `SELECT Posts.*
					FROM Posts
					JOIN Post_Likes ON Post_Likes.Post_ID = Posts.Post_ID
					WHERE Post_Likes.User_ID = ?
					AND Posts.Is_Active = 1
					AND Post_Likes.Post_Like = 1
					ORDER BY Posts.Creation_Time DESC;`
	data, err := dbHandler.DB.Query(statement, userID)
	if err != nil {
		return nil, err
	}
	defer data.Close()

	for data.Next() {
		var post Post
		err := data.Scan(
			&post.PostID,
			&post.PostText,
			&post.UserID,
			&post.ImageID,
			&post.CreatedByID,
			&post.CreationTime,
			&post.LastUpdatedByID,
			&post.LastUpdatedTime,
			&post.IsActive)
		if err != nil {
			return nil, err
		}
		poster, err := GetUserByID(post.UserID)
		if err != nil {
			return nil, err
		}
		var newDisplayedPost DisplayedPost
		newDisplayedPost.PosterUsername = poster.Username
		newDisplayedPost.PostID = post.PostID
		newDisplayedPost.PostTime = post.CreationTime
		newDisplayedPost.PostText = post.PostText
		categories, err := GetCategoriesByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.Categories = categories
		numberOfLikes, err := PostLikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfLikes = numberOfLikes

		numberOfDislikes, err := PostDislikesCount(post.PostID)
		if err != nil {
			return nil, err
		}
		newDisplayedPost.NumberOfDislikes = numberOfDislikes
		comments, err := GetCommentsByPostID(post.PostID)
		if err != nil {
			return nil, err
		}
		var displayCommnets []DisplayedComment
		for _, comment := range comments {
			commenter, err := GetUserByID(comment.CreatedByID)
			if err != nil {
				return nil, err
			}
			var newDisplayedComment DisplayedComment
			newDisplayedComment.CommentID = comment.CommentID
			newDisplayedComment.PostID = comment.PostID
			newDisplayedComment.CommenterUsername = commenter.Username
			newDisplayedComment.CommentText = comment.CommentText
			newDisplayedComment.CommentTime = comment.CreationTime

			numberOfLikes, err := CommentLikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfLikes = numberOfLikes

			numberOfDislikes, err := CommentDislikesCount(post.PostID, comment.CommentID)
			if err != nil {
				return nil, err
			}
			newDisplayedComment.NumberOfDislikes = numberOfDislikes

			displayCommnets = append(displayCommnets, newDisplayedComment)
		}

		newDisplayedPost.Comments = displayCommnets
		displayedPosts = append(displayedPosts, newDisplayedPost)
	}
	if err := data.Err(); err != nil {
		return nil, err
	}

	return displayedPosts, nil
}

func GetCategoriesByPostID(postID int) ([]string, error) {
	var categories []string
	statement := `SELECT Category_ID FROM Post_Categories WHERE Is_Active = 1 AND Post_ID = ?`
	data, err := dbHandler.DB.Query(statement, postID)
	if err != nil {
		return nil, err
	}
	defer data.Close()
	for data.Next() {
		var categoryID int
		err := data.Scan(
			&categoryID)
		if err != nil {
			return nil, err
		}
		categoryText, err := GetCategoryTextFromCategoryID(categoryID)
		if err != nil {
			return nil, err
		}
		categories = append(categories, categoryText)
	}
	return categories, nil
}

func GetCategoryTextFromCategoryID(categoryID int) (string, error) {
	statement := `SELECT Category_Text FROM Categories WHERE Category_ID = ?`

	var categoryText string
	err := dbHandler.DB.QueryRow(statement, categoryID).Scan(&categoryText)

	if err == sql.ErrNoRows {
		return "", fmt.Errorf("no category found with id: %v", categoryID)
	}
	if err != nil {
		return "0", err
	}
	return categoryText, nil
}

func PostLikesCount(postID int) (int, error) {
	var postLikesCount int
	statement := `SELECT COUNT(*) FROM Post_Likes WHERE Post_ID = ? AND Post_Like = 1 AND Is_Active = 1`
	err := dbHandler.DB.QueryRow(statement, postID).Scan(&postLikesCount)
	if err != nil {
		return 0, err
	}
	return postLikesCount, nil
}

func PostDislikesCount(postID int) (int, error) {
	var postDislikesCount int
	statement := `SELECT COUNT(*) FROM Post_Likes WHERE Post_ID = ? AND Post_Like = 0 AND Is_Active = 1`
	err := dbHandler.DB.QueryRow(statement, postID).Scan(&postDislikesCount)
	if err != nil {
		return 0, err
	}
	return postDislikesCount, nil
}

func CommentLikesCount(postID, commentID int) (int, error) {
	var commentLikesCount int
	statement := `SELECT COUNT(*) FROM Comment_Likes WHERE Post_ID = ? AND Comment_ID = ? AND Comment_Like = 1 AND Is_Active = 1`
	err := dbHandler.DB.QueryRow(statement, postID, commentID).Scan(&commentLikesCount)
	if err != nil {
		return 0, err
	}
	return commentLikesCount, nil
}

func CommentDislikesCount(postID, commentID int) (int, error) {
	var commentDislikesCount int
	statement := `SELECT COUNT(*) FROM Comment_Likes WHERE Post_ID = ? AND Comment_ID = ? AND Comment_Like = 0 AND Is_Active = 1`
	err := dbHandler.DB.QueryRow(statement, postID, commentID).Scan(&commentDislikesCount)
	if err != nil {
		return 0, err
	}
	return commentDislikesCount, nil
}

func PostCommentsCount(postID int) (int, error) {
	var postCommentsCount int
	statement := `SELECT COUNT(*) FROM Comments WHERE Post_ID = ? AND Is_Active = 1`
	err := dbHandler.DB.QueryRow(statement, postID).Scan(&postCommentsCount)
	if err != nil {
		return 0, err
	}
	return postCommentsCount, nil
}

// func RetrievePostLikes() ([]DisplayedPostLikes, error) {
// 	var allPostLikes []DisplayedPostLikes
// 	statement := `SELECT User_ID, Post_ID, Post_Like FROM Post_Likes WHERE Is_Active = 1`
// 	data, err := dbHandler.DB.Query(statement)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer data.Close()

// 	for data.Next() {
// 		var postLikes DisplayedPostLikes
// 		err := data.Scan(
// 			&postLikes.UserID,
// 			&postLikes.PostID,
// 			&postLikes.PostLike,
// 		)
// 		if err != nil {
// 			return nil, err
// 		}
// 		allPostLikes = append(allPostLikes, postLikes)
// 	}
// 	if err := data.Err(); err != nil {
// 		return nil, err
// 	}
// 	return allPostLikes, nil
// }

// func RetrieveCommentLikes() ([]DisplayedCommentLikes, error) {
// 	var allCommentLikes []DisplayedCommentLikes
// 	statement := `SELECT User_ID, Comment_ID, Comment_Like FROM Comment_Likes WHERE Is_Active = 1`
// 	data, err := dbHandler.DB.Query(statement)
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer data.Close()

// 	for data.Next() {
// 		var postLikes DisplayedCommentLikes
// 		err := data.Scan(
// 			&postLikes.UserID,
// 			&postLikes.CommentID,
// 			&postLikes.CommentLike,
// 		)
// 		if err != nil {
// 			return nil, err
// 		}
// 		allCommentLikes = append(allCommentLikes, postLikes)
// 	}
// 	if err := data.Err(); err != nil {
// 		return nil, err
// 	}
// 	return allCommentLikes, nil
// }
