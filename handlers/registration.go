package handlers

import (
	"fmt"
	"forum/store/dbConn"
	"net/http"
	"time"
)

type RegisterRequest struct {
	Username        string
	Email           string
	Password        string
	ConfirmPassword string
	FirstName       string
	LastName        string
	DateOfBirth     *time.Time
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

		userInfo:= GenerateNewValidUser(requestBody)

		if err= dbConn.CreateUser(userInfo); err!=nil {
			http.Error(w, err.Error() , http.StatusInternalServerError)
			return 
		}

		feedback := "Registration successful!"
		RenderSignUpFeedback(w, feedback, "success")
	} else {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
	}
}

// ============================================================
//                   Helper Functions
// ============================================================

func GenerateNewValidUser(requestInfo RegisterRequest) dbConn.User {
	user := dbConn.User {
		Username:    requestInfo.Username,
		Password:    requestInfo.Password,
		Email:       requestInfo.Email,
		FirstName:   requestInfo.FirstName,
		LastName:    requestInfo.LastName,
		DateOfBirth: requestInfo.DateOfBirth,
	}
	return user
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
	requestBody.DateOfBirth, err = ConvertStringToDate(dateStr)
	if err != nil {
		return requestBody, err
	}

	return requestBody, nil
}

func ConvertStringToDate(dateStr string) (*time.Time, error) {
	if dateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return &time.Time{}, fmt.Errorf("invalid date format, expected YYYY-MM-DD: %s", dateStr)
		}
		return &parsedDate, nil
	}
	return nil, nil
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
