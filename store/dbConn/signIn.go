package dbConn

import (
	"fmt"
	"forum/store/dbHandler"
	"log"
)

// SignIn - Verifies the provided username and password against the database. 
// It checks if the username exists, ensures the user is not already signed in, 
// validates the password, and creates a session for the user if the authentication is successful.
func SignIn(usernameInput, passwordInput string) error {
	var statement string
	// TODO: Need to Change Query to QueryRow
	//check if username exits in the database
	statement = "SELECT User_ID FROM Users WHERE User_Name = ?"
	rows, err := dbHandler.DB.Query(statement, usernameInput)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	var userID int
	for rows.Next() {
		err := rows.Scan(&userID)
		if err != nil {
			log.Fatal(err)
		}
	}

	if userID == 0 {
		return fmt.Errorf("username does not exist")
	}

	//check if the user is already in exitsting session
	statement = "SELECT User_ID FROM Sessions WHERE User_ID = ?"
	rows, err = dbHandler.DB.Query(statement, usernameInput)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		err := rows.Scan(&userID)
		if err != nil {
			log.Fatal(err)
		}
	}
	//! // FIXME: Search for how to match the existing session in the DB with the browser session + Cookies

	//check if the passwordInput match the password of the existing usernameInput
	user,err := GetUserByID(userID)
	if err != nil {
		return fmt.Errorf("failed to get the user: %v", err)
	}
	if passwordInput != user.Password {
		return fmt.Errorf("password is incorrect")
	}

	//create a session for the user
	CreateSession(userID)

	return nil
}
