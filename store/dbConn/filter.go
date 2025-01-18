package dbConn

// import (
//     "database/sql"
//     // Other necessary imports
// )

// func GetFilteredPosts(category, keyword string) ([]Post, error) {
//     var posts []Post

//     // Construct the SQL query with filtering criteria
//     query := "SELECT PostID, PostText, UserID, ImageID, CreatedByID, CreationTime FROM Posts WHERE IsActive = true"

//     // Add filtering conditions
//     if category != "" {
//         query += " AND CategoryID IN (SELECT CategoryID FROM Categories WHERE CategoryText = ?)"
//     }
//     if keyword != "" {
//         query += " AND PostText LIKE ?"
//     }

//     // Open a database connection
//     db, err := sql.Open("driver-name", "data-source")
//     if err != nil {
//         return nil, err
//     }
//     defer db.Close()

//     // Execute the query
//     rows, err := db.Query(query, category, "%"+keyword+"%")
//     if err != nil {
//         return nil, err
//     }
//     defer rows.Close()

//     for rows.Next() {
//         var post Post
//         if err := rows.Scan(&post.PostID, &post.PostText, &post.UserID, &post.ImageID, &post.CreatedByID, &post.CreationTime); err != nil {
//             return nil, err
//         }
//         posts = append(posts, post)
//     }

//     if err := rows.Err(); err != nil {
//         return nil, err
//     }

//     return posts, nil
// }