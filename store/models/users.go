package models

import (
	"database/sql"
	"log"
	"time"
)

type DBHandler struct {
	DB *sql.DB
}

type User struct {
	UserID                    int
	Username, Password, Email string
	FirstName, LastName       string
	DateOfBirth               time.Time
	UserRoleID                int
	CreatedByID               int
	CreationTime              time.Time
	LastUpdatedByID           int
	LastUpdatedTime           time.Time
	IsActive                  int //! // FIXME: shouldn't we make it a bool ?
}

//! // FIXME: Add Is_Active condition in all statements

func (dbHandler DBHandler) CreateUser(user User) {
	statement := `INSERT INTO Users 
(
    User_Name, 
    Password, 
    Email, 
    First_Name, 
    Last_Name, 
    Date_Of_Birth,  
    Created_By_ID,
    Creation_Time, 
    Last_Updated_By_ID, 
    Last_Updated_Time
)
VALUES (?,?,?,?,?,?,?,?,?,?)`
	//TODO: Check Created_By_ID later
	currentTime := time.Now().Format("2006-01-02 15:04:05")
	_, err := dbHandler.DB.Exec(statement, user.Username, user.Password, user.Email, user.FirstName, user.LastName, user.DateOfBirth, 1, currentTime, 1, currentTime)
	if err != nil {
		log.Fatal(err)
	}
}

func (dbHandler DBHandler) GetUserByID(userID int) User {
	statement := "SELECT * FROM Users WHERE User_ID = (?)"
	userData, err := dbHandler.DB.Query(statement, userID)
	if err != nil {
		log.Fatal(err)
	}
	var user User

	for userData.Next() {
		err := userData.Scan(&user.UserID, &user.Username, &user.Password, &user.Email, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.UserRoleID, &user.CreatedByID, &user.CreationTime, &user.LastUpdatedByID, &user.LastUpdatedTime, &user.IsActive)
		if err != nil {
			log.Fatal(err)
		}
	}
	return user
}

func (dbHandler DBHandler) UpdateUser(userID int) {
	user := dbHandler.GetUserByID(userID) // temp
	//! // FIXME: retrieve all user data from the front end

	statement := `UPDATE Users SET
	User_Name = ?,
	Email = ?,
	First_Name = ?,
	Last_Name = ?,
	Date_Of_Birth = ?
	WHERE User_ID = ?`
	_, err := dbHandler.DB.Exec(statement, user.Username, user.Email, user.FirstName, user.LastName, user.DateOfBirth, userID)
	if err != nil {
		log.Fatal(err)
	}
}

func (dbHandler DBHandler) DeleteUser(userID int) {
	statement := `DELETE FROM Users WHERE User_ID = ?`
	_, err := dbHandler.DB.Exec(statement, userID)
	if err != nil {
		log.Fatal(err)
	}
}
