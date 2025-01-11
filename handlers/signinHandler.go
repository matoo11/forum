package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// SigninHandler - Handles user sign-in by verifying credentials and managing the session or token.
func SigninHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		RenderTemplate(w, templates["signin"], nil)
		return
	}

	if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")

		if username == "" || password == "" {
			http.Error(w, "Username and password are required", http.StatusBadRequest)
			return
		}

		user, err := dbConn.VerifyUserPassword(username, password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		// Delete Expired Session for the User
		err = dbConn.DeleteInactiveSessionsForUser(user.UserID)
		if err != nil {
			http.Error(w, "Failed to delete inactive sessions", http.StatusInternalServerError)
			return
		}

		session, err := dbConn.GetActiveSessionForUser(user.UserID)
		if err != nil {
			fmt.Println(err)
			http.Error(w, "Failed to check active session", http.StatusInternalServerError)
			return
		}

		if session != nil && session.IsActive && session.ExpiryTime.After(time.Now()) {
			dbConn.DeleteSession(session.SessionID)
		}

		//! // BUG: Need to fix session creation where the session is being overwirted
		sessionID, err := dbConn.CreateSession(user.UserID)
		if err != nil {
			http.Error(w, "Failed to create session", http.StatusInternalServerError)
			return
		}

		SetSessionHandler(w, sessionID)

		// data := struct {
		// 	Username string
		// }{
		// 	Username: username,
		// }
		http.Redirect(w, r, "home", http.StatusFound)
		// RenderTemplate(w, templates["index"], data)

		//TODO: the render should be in the home handler use cookies to collect the data
	} else {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
	}

}

// SetSessionHandler - will setup the cookie in the browser
func SetSessionHandler(w http.ResponseWriter, sessionID string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Expires:  time.Now().Add(1 * time.Minute),
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
	})
}

// ! Function is not being called
func GetSessionHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Session not found", http.StatusUnauthorized)
		return
	}

	session, err := dbConn.GetSessionFromDB(cookie.Value)
	if err != nil {
		http.Error(w, "Failed to retrieve session", http.StatusInternalServerError)
		return
	}

	if !session.IsActive || session.ExpiryTime.Before(time.Now()) {
		http.Error(w, "Session expired or invalid", http.StatusUnauthorized)
		return
	}

	fmt.Fprintf(w, "Session ID: %s\n", session.SessionID)
	fmt.Fprintf(w, "User ID: %d\n", session.UserID)
	fmt.Fprintf(w, "Session Expiry: %s\n", session.ExpiryTime)
	fmt.Fprintf(w, "Is Active: %v\n", session.IsActive)
}
