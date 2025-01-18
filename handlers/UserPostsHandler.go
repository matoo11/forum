package handlers

// import (
// 	"forum/store/dbConn"
// 	"forum/store/dbHandler"
// 	"net/http"
// 	"html/template"
// )

// func UserPostsHandler(w http.ResponseWriter, r *http.Request) {
// 	// Get the session and retrieve the logged-in user ID
// 	session, err := dbConn.GetSessionFromCookie(r)
// 	if err != nil || session.UserID == 0 {
// 		http.Error(w, "Unauthorized: Please log in to view your posts", http.StatusUnauthorized)
// 		return
// 	}

// 	LoggedinUserID := session.UserID

// 	// Fetch only posts from the logged-in user

// 	posts, err := dbConn.GetPostsByUserID(dbHandler.DB, LoggedinUserID)
// 	if err != nil {
// 		http.Error(w, "Error retrieving user posts", http.StatusInternalServerError)
// 		return
// 	}

// 	// Render the template with the posts for the logged-in user
// 	data := struct {
// 		Posts []dbConn.Post
// 	}{
// 		Posts: posts,
// 	}

// 	tmpl, err := template.ParseFiles("userPosts.html") // You can also reuse "home.html"
// 	if err != nil {
// 		http.Error(w, "Error parsing template", http.StatusInternalServerError)
// 		return
// 	}

// 	err = tmpl.Execute(w, data)
// 	if err != nil {
// 		http.Error(w, "Error rendering template", http.StatusInternalServerError)
// 	}

// }