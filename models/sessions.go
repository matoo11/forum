package models

import (
	"log"
	"time"

	"github.com/google/uuid"
)

type Session struct {
	SessionID       string
	ExpiryTime      time.Time
	UserID          int
	CreatedByID     int
	CreationTime    time.Time
	LastUpdatedByID int
	LastUpdatedTime time.Time
	IsActive        int //TODO: shouldn't we make it a bool ?
}

func (dbHandler DBHandler) CreateSession(userID int) error {
	statement := `INSERT INTO Sessions 
	(
		Session_ID, 
		Expiry_Time, 
		User_ID,  
		Created_By_ID,
		Creation_Time, 
		Last_Updated_By_ID, 
		Last_Updated_Time
	)
	VALUES (?,?,?,?,?,?,?)`
	currentTime := time.Now()
	expiryTime := currentTime.Add(5 * time.Minute)

	formattedCurrentTime := currentTime.Format("2006-01-02 15:04:05")
	formattedExpiryTime := expiryTime.Format("2006-01-02 15:04:05")
	sessionID := uuid.New()

	_, err := dbHandler.DB.Exec(statement, sessionID, formattedExpiryTime, userID, userID, formattedCurrentTime, userID, formattedCurrentTime)
	if err != nil {
		log.Fatal(err)
	}
	return nil
}
