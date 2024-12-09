### Structure of the website
- welcome page
- sign in page
- register page
- home page
  - post element
  - Comment element
  - like element
  - categories filter
  - add post button
  - upload image button
- profile page
- settings
- Administrator page
- Activities page per user


## useful code for later use
```go
	// Insert some data into the table
	insertSQL := `INSERT INTO users (name, email) VALUES (?, ?)`
	_, err = db.Exec(insertSQL, "Alice", "alice@example.com")
	if err != nil {
		log.Fatal(err)
	}

	_, err = db.Exec(insertSQL, "Bob", "bob@example.com")
	if err != nil {
		log.Fatal(err)
	}

	// Query the database and fetch the results
	rows, err := db.Query("SELECT id, name, email FROM users")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	// Print the results of the query
	for rows.Next() {
		var id int
		var name, email string
		err := rows.Scan(&id, &name, &email)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("ID: %d, Name: %s, Email: %s\n", id, name, email)
	}

	// Check for any errors after iterating over the rows
	err = rows.Err()
	if err != nil {
		log.Fatal(err)
	}
```





