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

// ============================================================
//                   Main Functions
// ============================================================

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		RenderTemplate(w, templates["signup"], nil)
		return
	}

	if r.Method == http.MethodPost {
		requestBody, err := ParseSignUpRequest(r)
		if err != nil {
			http.Error(w, "error parsing signup request", http.StatusBadRequest)
			return
		}

		err = VerifyUserInfo(requestBody)
		if err != nil {
			feedback := err.Error()
			RenderSignUpFeedback(w, feedback, "error")
			return
		}

		// TODO: Need to Create a Function that will take the requestBody and return a User Struct Type

		feedback := "Registration successful!"
		RenderSignUpFeedback(w, feedback, "success")
	} else {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
	}
}

// ============================================================
//                   Helper Functions
// ============================================================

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
	requestBody.DateOfBirth, err = ConvertStringToDate(dateStr)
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

func RenderSignUpFeedback(w http.ResponseWriter, feedback string, feedbackType string) {
	signUpFeedback := struct {
		Feedback     string
		FeedbackType string
	}{
		Feedback:     feedback,
		FeedbackType: feedbackType,
	}
	RenderTemplate(w, templates["signup"], signUpFeedback)
}
