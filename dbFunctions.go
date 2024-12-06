package main

import (
	"database/sql"
	"log"
	"time"
)

type ForumDB struct {
	*sql.DB
}

type User struct {
	UserID                    int
	UserName, Password, Email string
	FirstName, LastName       string
	DateOfBirth               time.Time
	UserRoleID                int
}

func (db ForumDB) CreateUser(user User) {
	statement := "INSERT INTO Users (User_Name,Password,Email,First_Name,Last_Name,Date_Of_Birth) VALUES (?,?,?,?,?,?)"
	_, err := db.Exec(statement, user.UserName, user.Password, user.Email, user.FirstName, user.LastName, user.DateOfBirth)
	if err != nil {
		log.Fatal(err)
	}
}

func (db ForumDB) GetUserByID(userID int) User {
	statement := "SELECT * FROM Users WHERE User_ID = (?)"
	UserData, err := db.Query(statement, userID)
	if err != nil {
		log.Fatal(err)
	}
	var user User

	for UserData.Next() {
		err := UserData.Scan(&user.UserID, &user.UserName, &user.Password, &user.Email, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.UserRoleID)
		if err != nil {
			log.Fatal(err)
		}
	}
	return user
}

func (db ForumDB) UpdateUser(userID int) {
	user:= db.GetUserByID(userID) // temp
	//TO DO: retrieve all user data from the front end

	statement := `UPDATE Users SET
	User_Name = ?,
	Email = ?,
	First_Name = ?,
	Last_Name = ?,
	Date_Of_Birth = ?
	WHERE User_ID = ?`
	_, err := db.Exec(statement, user.UserName, user.Email, user.FirstName, user.LastName, user.DateOfBirth, userID)
	if err != nil {
		log.Fatal(err)
	}
}

func (db ForumDB) DeleteUser(userID int) {
	statement := `DELETE FROM Users WHERE User_ID = ?`
	_,err:= db.Exec(statement, userID)
	if err != nil {
		log.Fatal(err)
	}
}


