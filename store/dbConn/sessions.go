package dbConn

import (
	"forum/store/dbHandler"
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
	IsActive        int //! // FIXME: shouldn't we make it a bool ?
}

func CreateSession(userID int) error {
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

//===================================================================================

// TODO: Create a DeleteSession Method
//? This method removes a session from the DB when a user logs out
//* Parameter: sessionID - type int
//* Return: error

//===================================================================================

// TODO: Create a GetSessionByUUID Method
//? This method retrieves a session from the database by its sessionID or UUID
//* Parameter: sessionID - type int
//* Return: session - type Session

//===================================================================================

// TODO: Create a DeleteExpiredSessions
//? This method cleans up expired sessions from the DB
//* Parameter: None
//* Return: error

//===================================================================================

// TODO: Create a ValidateSession or VerifySession Method
//? This method confirms if a session is valid based on its sessionID
//* Parameter: sessionID - type int
//* Return: error

//===================================================================================

// TODO: Create a GetActiveSessionsByUser Method
//? This method retrieves all active sessions for a specific user
//! This method might be userful because only 1 active session per user is allowed
//* Parameter: userID - type int
//* Return: sessions - type []Session

//===================================================================================
