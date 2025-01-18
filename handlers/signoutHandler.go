package handlers

import (
	"forum/store/dbConn"
	"net/http"
	"time"
)

// SignoutHanlder - Handles user sign-out by invalidating the user's session or token.
func SignoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		err := dbConn.DeleteSession(cookie.Value)
		if err != nil {
			http.Error(w, "Failed to delete session", http.StatusInternalServerError)
			return
		}
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Expires:  time.Now().Add(-1 * time.Hour),
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
	})

	http.Redirect(w, r, "/", http.StatusFound)
}
