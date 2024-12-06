package models

import "log"

func (dbHandler DBHandler) CreatePost(user User) {
	statement := "INSERT INTO Users (User_Name,Password,Email,First_Name,Last_Name,Date_Of_Birth) VALUES (?,?,?,?,?,?)"
	_, err := dbHandler.DB.Exec(statement, user.UserName, user.Password, user.Email, user.FirstName, user.LastName, user.DateOfBirth)
	if err != nil {
		log.Fatal(err)
	}
}
