package models

import (
	"fmt"
	"log"
)

func (dbHandler DBHandler) SignIn(userNameInput, passwordInput string) error {
	//check if the user is already in exitsting session
	//check if username exits in the database
	//check if the password match the username
	//create a session for the user

	//check if username exits in the database
	statement := "SELECT User_ID FROM Users WHERE User_Name = ?"
	rows, err := dbHandler.DB.Query(statement, userNameInput)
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

	//check if the passwordInput match the password of the existing userNameInput
	user := dbHandler.GetUserByID(userID)
	if passwordInput != user.Password {
		return fmt.Errorf("password is incorrect")
	}

	dbHandler.CreateSession(userID)

	return nil
}
