package main

import("database/sql")

type user struct {
	userName string;
	password string;
	
}

func (db *sql.DB) CreateUser(userName string) {
	
}