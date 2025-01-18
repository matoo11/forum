package dbConn

import (
    "database/sql"
)

type BlogPost struct {
    ID      int
    Title   string
    Content string
}

func GetAllPosts(db *sql.DB) ([]BlogPost, error) {
    var posts []BlogPost

    query := "SELECT id, title, content FROM posts" // Adjust the query as needed
    rows, err := db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var post BlogPost
        if err := rows.Scan(&post.ID, &post.Title, &post.Content); err != nil {
            return nil, err
        }
        posts = append(posts, post)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return posts, nil
}