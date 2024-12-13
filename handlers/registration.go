package handlers

import (
	"encoding/json"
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
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // Prevent unknown fields

	err := decoder.Decode(&requestBody)
	return requestBody, err
}

// registerHandler handles the sign-up process
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	requestBody, err := ParseSignUpRequest(r)
	if err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	fmt.Println(requestBody) //! // FIXME: Validation of the data in the requestBody

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Registration successful"))
}
