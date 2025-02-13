package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
)

var LoggedInUsername string
var LoggedInUserID int

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// postLikes, _ := dbConn.RetrievePostLikes()
	// for i := 0; i < len(postLikes); i++ {
	// 	if postLikes[i].PostLike != nil {
	// 		fmt.Println(*postLikes[i].PostLike)
	// 	} else {
	// 		fmt.Println(postLikes[i].PostLike)
	// 	}
	// }
	session, err := dbConn.GetSessionFromCookie(r)
	if err != nil {
		LoggedInUserID = 0
		LoggedInUsername = ""
	} else {
		user, err := dbConn.GetUserByID(session.UserID)
		if err != nil {
			fmt.Println(err)
		}
		LoggedInUserID = session.UserID
		LoggedInUsername = user.Username
	}
	if r.Method == http.MethodGet {
		var displayedPosts []dbConn.DisplayedPost
		var err error
		category := r.URL.Query().Get("category")
		if category != "" {
			displayedPosts, err = dbConn.RetrieveAllDataForDisplayByCategory(category)
			if err != nil {
				fmt.Println(err)
				return
			}
			data := dbConn.Data{
				Username:       LoggedInUsername,
				DisplayedPosts: displayedPosts,
			}
			RenderTemplate(w, "./web/templates/home.html", data)
			return
		}
		myPosts := r.URL.Query().Get("myposts")
		if myPosts != "" {
			displayedPosts, err = dbConn.RetrieveAllDataForDisplayByUserID(LoggedInUserID)
			if err != nil {
				fmt.Println(err)
				return
			}
			data := dbConn.Data{
				Username:       LoggedInUsername,
				DisplayedPosts: displayedPosts,
			}
			RenderTemplate(w, "./web/templates/home.html", data)
			return
		}
		myLikedPosts := r.URL.Query().Get("mylikedposts")
		if myLikedPosts != "" {
			displayedPosts, err = dbConn.RetrieveAllDataForDisplayByLikedPost(LoggedInUserID)
			if err != nil {
				fmt.Println(err)
				return
			}
			data := dbConn.Data{
				Username:       LoggedInUsername,
				DisplayedPosts: displayedPosts,
			}
			RenderTemplate(w, "./web/templates/home.html", data)
			return
		}
		displayedPosts, err = dbConn.RetrieveAllDataForDisplay()
		if err != nil {
			fmt.Println(err)
			return
		}
		data := dbConn.Data{
			Username:       LoggedInUsername,
			DisplayedPosts: displayedPosts,
		}
		RenderTemplate(w, "./web/templates/home.html", data)
		return
	}

	if r.Method == http.MethodPost {
		CreatePostHandler(w, r)
		return
	}

	ErrorPage(w, http.StatusMethodNotAllowed)
}
