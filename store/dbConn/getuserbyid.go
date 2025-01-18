package dbConn

import (
    "database/sql"
    "fmt"
)

var db *sql.DB

func InitDB(dataSourceName string) error {
    var err error
    db, err = sql.Open("mysql", dataSourceName)
    if err != nil {
        return err
    }
    return db.Ping()
}

func GetUsernameByID(userID int) (string, error) {
    var username string
    query := "SELECT username FROM users WHERE id = ?"
    err := db.QueryRow(query, userID).Scan(&username)
    if err != nil {
        if err == sql.ErrNoRows {
            return "", fmt.Errorf("no user found with id %d", userID)
        }
        return "", err
    }
    return username, nil
}

