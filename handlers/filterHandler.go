package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
)

func FilterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		category := r.URL.Query().Get("category")

		posts, err := dbConn.GetPostsByCategory(category)
		if err != nil {
			fmt.Println(err)
		}
		RenderTemplate(w, "./web/templates/sayedhome.html", posts)
	}
}
