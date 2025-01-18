package dbConn

import (
	"database/sql"
	"fmt"
	"forum/store/dbHandler"
	"strings"
	"time"
)

type Post struct {
	PostID          int
	PostText        string
	UserID, ImageID int
	CategoryID      []string
	Username        string
	CreatedByID     int
	CreationTime    string
	LastUpdatedByID int
	LastUpdatedTime time.Time
	IsActive        bool
	Comments        []Comment
}

func CreatePost(post Post) error {
	// post := Post{
	// 	PostText:    "asdfadsf",
	// 	UserID:      2,
	// 	ImageID:     12,
	// 	CreatedByID: 22,
	// }
	statement := `INSERT INTO Posts
    (
        Post_Text,
        User_ID,
        Image_ID,
        Created_By_ID,
        Creation_Time,
        Last_Updated_By_ID,
        Last_Updated_Time
    )
	VALUES
    (?, ?, ?, ?, ?, ?, ?)`

	formattedCurrentTime := time.Now().Format("2006-01-02 15:04:05")

	_, err := dbHandler.DB.Exec(
		statement,
		post.PostText,
		post.UserID,
		post.ImageID,
		post.CreatedByID,
		formattedCurrentTime,
		post.LastUpdatedByID,
		formattedCurrentTime,
	)
	if err != nil {
		return err
	}

	statement = `SELECT Post_ID FROM Posts
				ORDER BY Post_ID DESC
				LIMIT 1;`

	var postID int
	err = dbHandler.DB.QueryRow(statement).Scan(&postID)
	if err != nil {
		return err
	}

	statement = `INSERT INTO Post_Categories
    (
        Post_ID,
        Category_ID,
        Created_By_ID,
        Creation_Time,
        Last_Updated_By_ID,
        Last_Updated_Time
    )
	VALUES
    (?, ?, ?, ?, ?, ?)`

	for _, category := range post.CategoryID {
		fmt.Println(category)
		categoryID, err := GetCategoryIDFromCategoryText(category)
		if err != nil {
			return err
		}

		_, err = dbHandler.DB.Exec(
			statement,
			postID,
			categoryID,
			post.CreatedByID,
			formattedCurrentTime,
			post.LastUpdatedByID,
			formattedCurrentTime,
		)
		if err != nil {
			return err
		}

	}
	return nil
}

func GetCategoryIDFromCategoryText(categoryText string) (int, error) {
	statement := `SELECT Category_ID FROM Categories WHERE Category_Text = ?`

	var CategoryID int
	err := dbHandler.DB.QueryRow(statement, categoryText).Scan(&CategoryID)

	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("no category found with text: %s", categoryText)
	}
	if err != nil {
		return 0, err
	}
	return CategoryID, nil
}

func CreatePostWithImage(post Post) error {
	//! // FIXME: CreateImage Method
	statement := `INSERT INTO Posts 
		(
            Post_Text, 
            User_ID, 
            Image_ID, 
            Created_By_ID, 
            Creation_Time, 
            Last_Updated_By_ID, 
            Last_Updated_Time, 
        ) 
        VALUES (?, ?, ?, ?, ?, ?, ?)`

	formattedCurrentTime := time.Now().Format("2006-01-02 15:04:05")

	_, err := dbHandler.DB.Exec(
		statement,
		post.PostText,
		post.UserID,
		post.ImageID,
		post.CreatedByID,
		formattedCurrentTime,
		post.LastUpdatedByID,
		formattedCurrentTime,
	)
	if err != nil {
		return err
	}

	return nil
}

//===================================================================================

// TODO: Create a DeletePost Method
// ? This method deletes the post from the DB
// ! Check if the post belong to the current active user
// * Parameter: post - type Post
// * Return: error
func DeletePost(post Post) error {
	statement := "DELETE FROM Posts WHERE Post_ID = ?"

	_, err := dbHandler.DB.Exec(statement, post.PostID)
	if err != nil {
		return err
	}
	return nil
}

//===================================================================================

// TODO: Create a GetAllPosts Method
// ? This method retrives all posts from the DB
// ! We need to limit the amount of posts retrived from the database
// * Parameter: limits - type int
// *Return: posts - type []Post
func GetPosts() []Post {
	statement := "SELECT * FROM Posts ORDER BY Creation_Time DESC"

	rows, err := dbHandler.DB.Query(statement)
	if err != nil {
		fmt.Println("error here")
		return nil
	}

	var posts []Post
	for rows.Next() {
		var post Post
		var Ctime time.Time
		if err := rows.Scan(
			&post.PostID,
			&post.PostText,
			&post.UserID,
			&post.ImageID,
			&post.CreatedByID,
			&Ctime,
			&post.LastUpdatedByID,
			&post.LastUpdatedTime,
			&post.IsActive,
		); err != nil {
			fmt.Println("Error rows")
		}
		user, err := GetUserByID(post.UserID)
		if err != nil {
			fmt.Println(err)
		}
		commentss, err := GetCommentsByPostID(post.PostID)
		if err != nil {
			fmt.Println(err)
		}
		post.Comments = commentss

		post.CreationTime = Ctime.Format("2006-01-02 15:04:05")
		post.Username = user.Username
		posts = append(posts, post)
	}

	return posts
}

func GetUserFromPost(postID int) (string, error) {
	query := `
		SELECT u.User_Name
		FROM Users u
		JOIN Posts p ON u.User_ID = p.User_ID
		WHERE p.Post_ID = ?;
	`

	row := dbHandler.DB.QueryRow(query, postID)

	var username string
	err := row.Scan(&username)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no user found for post ID %d", postID)
		}
		return "", err
	}

	return username, nil
}

//===================================================================================

func GetPostTextByID(postID int) (string, error) {
	query := `SELECT Post_Text FROM Posts WHERE Post_ID = ?`
	row := dbHandler.DB.QueryRow(query, postID)
	var postText string
	err := row.Scan(&postText)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("no post found with ID %d", postID)
		}
		return "", err
	}
	return postText, nil
}

// TODO: Create a GetPostsByUserID Method
//? This method retrieves all posts made by a specific user
//! We need to limit the amount of posts taken from the database to the most recent posts only
//* Parameter: userID - type int
//* Return: posts - type []Post

//===================================================================================

// TODO: Create a GetPostByID Method
//? This Method retrieves a specific post by its ID
//* Parameter: postID - type int
//* Return: post - type Post

//===================================================================================

func ConvertBlogPostToPost(blogPost BlogPost) Post {
    return Post{
        PostID:          blogPost.ID, // Assuming ID maps to PostID
        PostText:        blogPost.Content,
        UserID:          0, // Placeholder, set as needed
        ImageID:         0, // Placeholder, set as needed
        CategoryID:      []string{}, // Placeholder, set as needed
        Username:        "", // Placeholder, set as needed
        CreatedByID:     0, // Placeholder, set as needed
        CreationTime:    "", // Placeholder, set as needed
        LastUpdatedByID: 0, // Placeholder, set as needed
        LastUpdatedTime: time.Time{}, // Placeholder, set as needed
        IsActive:        true, // Set based on your logic
        Comments:        []Comment{}, // Placeholder, set as needed
    }
}
func GetPostsByCategories(categoryNames []string) ([]Post, error) {
    var posts []Post

    // Check if the database connection is nil
    if dbHandler.DB == nil {
        return nil, fmt.Errorf("database connection is not initialized")
    }

    // Step 1: Check if "General" is in the categoryNames
    isGeneralSelected := false
    for _, name := range categoryNames {
        if name == "General" {
            isGeneralSelected = true
            break
        }
    }

    if isGeneralSelected {
        // If "General" is selected, fetch all posts
        query := `
            SELECT DISTINCT p.Post_ID, p.Post_Text, p.User_ID, p.Image_ID, u.User_Name, 
                            p.Created_By_ID, p.Creation_Time, p.Last_Updated_By_ID, 
                            p.Last_Updated_Time, p.Is_Active
            FROM Posts p
            INNER JOIN Users u ON p.User_ID = u.User_ID
            WHERE p.Is_Active = TRUE
        `
        rows, err := dbHandler.DB.Query(query)
        if err != nil {
            return nil, fmt.Errorf("error fetching all posts: %v", err)
        }
        defer rows.Close()

        for rows.Next() {
            var post Post
            if err := rows.Scan(&post.PostID, &post.PostText, &post.UserID, &post.ImageID, &post.Username,
                &post.CreatedByID, &post.CreationTime, &post.LastUpdatedByID,
                &post.LastUpdatedTime, &post.IsActive); err != nil {
                return nil, fmt.Errorf("error scanning post: %v", err)
            }
            posts = append(posts, post)
        }
        return posts, nil
    }

    // Step 2: Fetch Category IDs for non-"General" categories
    placeholders := make([]string, len(categoryNames))
    for i := range categoryNames {
        placeholders[i] = "?"
    }

    categoryQuery := `
        SELECT Category_ID 
        FROM Categories 
        WHERE Category_Text IN (` + strings.Join(placeholders, ",") + `)
          AND Is_Active = TRUE
    `
    args := make([]interface{}, len(categoryNames))
    for i, name := range categoryNames {
        args[i] = name
    }

    rows, err := dbHandler.DB.Query(categoryQuery, args...)
    if err != nil {
        return nil, fmt.Errorf("error fetching category IDs: %v", err)
    }
    defer rows.Close()

    var categoryIDs []int
    for rows.Next() {
        var categoryID int
        if err := rows.Scan(&categoryID); err != nil {
            return nil, fmt.Errorf("error scanning category ID: %v", err)
        }
        categoryIDs = append(categoryIDs, categoryID)
    }
    if len(categoryIDs) == 0 {
        return posts, nil // No matching categories found
    }

    // Step 3: Fetch Posts by Category IDs
    placeholders = make([]string, len(categoryIDs))
    for i := range categoryIDs {
        placeholders[i] = "?"
    }

    postQuery := `
        SELECT DISTINCT p.Post_ID, p.Post_Text, p.User_ID, p.Image_ID, u.User_Name, 
                        p.Created_By_ID, p.Creation_Time, p.Last_Updated_By_ID, 
                        p.Last_Updated_Time, p.Is_Active
        FROM Posts p
        INNER JOIN Post_Categories pc ON p.Post_ID = pc.Post_ID
        INNER JOIN Users u ON p.User_ID = u.User_ID
        WHERE pc.Category_ID IN (` + strings.Join(placeholders, ",") + `)
          AND p.Is_Active = TRUE
    `
    postArgs := make([]interface{}, len(categoryIDs))
    for i, id := range categoryIDs {
        postArgs[i] = id
    }

    rows, err = dbHandler.DB.Query(postQuery, postArgs...)
    if err != nil {
        return nil, fmt.Errorf("error fetching posts: %v", err)
    }
    defer rows.Close()

    for rows.Next() {
        var post Post
        if err := rows.Scan(&post.PostID, &post.PostText, &post.UserID, &post.ImageID, &post.Username,
            &post.CreatedByID, &post.CreationTime, &post.LastUpdatedByID,
            &post.LastUpdatedTime, &post.IsActive); err != nil {
            return nil, fmt.Errorf("error scanning post: %v", err)
        }
        posts = append(posts, post)
    }

    return posts, nil
}


