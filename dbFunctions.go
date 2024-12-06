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
	UserName,Password,Email string;
	FirstName,LastName string;
	DateOfBirth time.Time;
	UserRoleID int;
}

func (db ForumDB) CreateUser(user User) {
	statement:= "INSERT INTO Users (User_Name,Password,Email,First_Name,Last_Name,Date_Of_Birth) VALUES (?,?,?,?,?,?)"
	_,err:=db.Exec(statement,user.UserName,user.Password,user.Email,user.FirstName,user.LastName,user.DateOfBirth)
	if err != nil {
		log.Fatal(err)
	}
}