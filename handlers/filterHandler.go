package handlers

import (
	"forum/store/dbConn"
	"html/template"
	"net/http"
)

func FilterPostsHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	categories := r.Form["category"]

	// Default to "General" if no categories are selected
	if len(categories) == 0 {
		categories = []string{"General"}
	}

	// Retrieve posts based on selected categories
	posts, err := dbConn.GetPostsByCategories(categories)
	if err != nil {
		http.Error(w, "Error retrieving posts", http.StatusInternalServerError)
		return
	}

	// Parse the HTML template file
	tmpl, err := template.ParseFiles("./web/templates/sayedhome.html")
	if err != nil {
		http.Error(w, "Error loading template", http.StatusInternalServerError)
		return
	}

	// Pass the filtered posts to the template
	data := struct {
		Posts []dbConn.Post
	}{
		Posts: posts,
	}

	// Render the template with the filtered posts
	err = tmpl.Execute(w, data)
	if err != nil {
		http.Error(w, "Error rendering template", http.StatusInternalServerError)
		return
	}
}
