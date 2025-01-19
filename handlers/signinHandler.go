package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func SigninHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		errorMessage := r.URL.Query().Get("error")
		var errorText string
		switch errorMessage {
		case "postLike":
			errorText = "You need to sign in to like a post. Please log in and try again."

		case "postDislike":
			errorText = "You need to sign in to dislike a post. Please log in and try again."

		case "commentLike":
			errorText = "You need to sign in to like a comment. Please log in and try again."

		case "commentDislike":
			errorText = "You need to sign in to dislike a comment. Please log in and try again."

		case "createPost":
			errorText = "You need to sign in to create a post. Please log in and try again."

		case "createComment":
			errorText = "You need to sign in to add a comment. Please log in and try again."

		default:
			errorText = ""
		}

		RenderTemplate(w, templates["signin"], errorText)
		return
	}
	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")
		username = strings.TrimSpace(username)

		if username == "" || password == "" {
			ErrorPage(w, http.StatusBadRequest)
			return
		}
		user, err := dbConn.VerifyUserPassword(username, password)
		if err != nil {
			ErrorPage(w, http.StatusBadRequest)
			return
		}
		err = dbConn.DeleteInactiveSessionsForUser(user.UserID)
		if err != nil {
			ErrorPage(w, http.StatusInternalServerError)
			return
		}

		session, err := dbConn.GetActiveSessionForUser(user.UserID)
		if err != nil {
			ErrorPage(w, http.StatusInternalServerError)
			return
		}
		if session != nil && session.IsActive && session.ExpiryTime.After(time.Now()) {
			_, err := r.Cookie("session_id")
			if err != nil {
				if err == http.ErrNoCookie {
					dbConn.DeleteSession(session.SessionID)
					sessionID, err := dbConn.CreateSession(user.UserID)
					if err != nil {
						ErrorPage(w, http.StatusInternalServerError)
						return
					}
					SetSessionHandler(w, sessionID)
				} else {
					ErrorPage(w, http.StatusInternalServerError)
					return
				}
			} else {

				session, err := dbConn.GetActiveSessionForUser(user.UserID)
				if err != nil {
					ErrorPage(w, http.StatusInternalServerError)
					return
				}
				cookie, err := r.Cookie("session_id")
				if err != nil {
					ErrorPage(w, http.StatusInternalServerError)
					return
				}
				if cookie.Value == session.SessionID {
					SetSessionHandler(w, session.SessionID)
				} else {
					dbConn.DeleteSession(session.SessionID)
					sessionID, err := dbConn.CreateSession(user.UserID)
					if err != nil {
						ErrorPage(w, http.StatusInternalServerError)
						return
					}
					SetSessionHandler(w, sessionID)
				}

			}
		} else {
			sessionID, err := dbConn.CreateSession(user.UserID)
			if err != nil {
				ErrorPage(w, http.StatusInternalServerError)
				return
			}
			SetSessionHandler(w, sessionID)
		}
		http.Redirect(w, r, "/home", http.StatusFound)

	} else {
		ErrorPage(w, http.StatusMethodNotAllowed)
	}
}

// func RenderSigninFeedback(w http.ResponseWriter, feedback string) {
// 	signUpFeedback := struct {
// 		Feedback string
// 	}{
// 		Feedback: feedback,
// 	}
// 	RenderTemplate(w, templates["signin"], signUpFeedback)
// }

// func GetSessionHandler(w http.ResponseWriter, r *http.Request) {
// 	cookie, err := r.Cookie("session_id")
// 	if err != nil {
// 		http.Error(w, "Session not found", http.StatusUnauthorized)
// 		return
// 	}

// 	session, err := dbConn.GetSessionFromDB(cookie.Value)
// 	if err != nil {
// 		http.Error(w, "Failed to retrieve session", http.StatusInternalServerError)
// 		return
// 	}

// 	if !session.IsActive || session.ExpiryTime.Before(time.Now()) {
// 		http.Error(w, "Session expired or invalid", http.StatusUnauthorized)
// 		return
// 	}

// 	fmt.Fprintf(w, "Session ID: %s\n", session.SessionID)
// 	fmt.Fprintf(w, "User ID: %d\n", session.UserID)
// 	fmt.Fprintf(w, "Session Expiry: %s\n", session.ExpiryTime)
// 	fmt.Fprintf(w, "Is Active: %v\n", session.IsActive)
// }
