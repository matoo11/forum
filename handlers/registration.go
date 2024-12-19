package handlers

import (
	"fmt"
	"net/http"
	"time"
)

type RegisterRequest struct {
	Username        string    `json:"username"`
	Email           string    `json:"email"`
	Password        string    `json:"password"`
	ConfirmPassword string    `json:"confirmPassword"`
	FirstName       string    `json:"firstName"`
	LastName        string    `json:"lastName"`
	DateOfBirth     time.Time `json:"dateOfBirth"`
}

// ParseSignUpRequest extracts the sign-up request data from the "Front End"
func ParseSignUpRequest(r *http.Request) (RegisterRequest, error) {
	var requestBody RegisterRequest

	err := r.ParseForm()
	if err != nil {
		return requestBody, err
	}

	requestBody.Username = r.FormValue("username")
	requestBody.Email = r.FormValue("email")
	requestBody.Password = r.FormValue("password")
	requestBody.ConfirmPassword = r.FormValue("confirmPassword")
	requestBody.FirstName = r.FormValue("firstName")
	requestBody.LastName = r.FormValue("lastName")

	dateStr := r.FormValue("dateOfBirth")
	requestBody.DateOfBirth ,err = ConvertStringToDate(dateStr)
	if err != nil {
		return requestBody, err
	}

	return requestBody, nil
}

func ConvertStringToDate(dateStr string) (time.Time, error) {
	parsedDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date format, expected YYYY-MM-DD: %s", dateStr)
	}
	return parsedDate, nil
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		RenderTemplate(w, templates["signup"], nil)
		return
	}

	if r.Method == http.MethodPost {
		requestBody, err := ParseSignUpRequest(r)
		if err != nil {
			http.Error(w, "Invalid JSON format", http.StatusBadRequest)
			return
		}
		fmt.Println(requestBody)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Registration successful"))
	} else {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
	}
	//! // FIXME: Validation of the data in the requestBody

}
