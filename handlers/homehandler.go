package handlers

import "net/http"

func homeHandler1(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		RenderTemplate(w, templates["home"], nil)
		return
	}
	http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
}