# Forum Project Structure

## handlers package
The `handlers` package is responsible for managing user-related actions such as sign-in, 
sign-out, sign-up, and user verification. It processes incoming HTTP requests and directs 
them to the appropriate handler functions. These handlers handle authentication, input 
validation, session management, and error responses.

| **File Name**    | **Description**                                                                                                |
|------------------|----------------------------------------------------------------------------------------------------------------|
| `routes`         | Defines the routing logic for handling incoming HTTP requests and mapping them to corresponding handlers.      |
| `signinHandler`  | Handles user sign-in by verifying credentials and managing the session or token.                               |
| `signoutHandler` | Handles user sign-out by invalidating the user's session or token.                                             |
| `signupHandler`  | Handles user sign-up by verifying the user's details, creating a new user, and storing the user's information. |
| `verifyUserInfo` | Verifies the provided user details, ensuring they meet validation criteria.                                    |

---

## store package
The `store` package handles all database-related operations, including interacting with the database,
querying data, and performing CRUD (Create, Read, Update, Delete) operations. It abstracts the logic
for storing and retrieving user data, managing database connections, and ensuring data integrity.
This package also includes functions for initializing the database connection and managing migrations.

### dbConn
Responsible for establishing and managing the database connection,
ensuring the application can interact with the database reliably.

| **File Name**  | **Description**                                                                                            |
|----------------|------------------------------------------------------------------------------------------------------------|
| `Users`        | Manages all operations related to users (creating, updating, retrieving, and deleting) in the database.    |
| `Posts`        | Manages all operations related to posts (creating, updating, retrieving, and deleting) in the database.    |
| `Comments`     | Manages all operations related to comments (creating, updating, retrieving, and deleting) in the database. |
| `Sessions`     | Manages all operations related to sessions (creating, updating, and invalidating) in the database.         |
| `PostLikes`    | Manages all operations related to post likes (adding, removing, and retrieving) in the database.           |
| `CommentLikes` | Manages all operations related to comment likes (adding, removing, and retrieving) in the database.        |
| `signin`       | Manages the sign-in process by comparing user input and existing sessions with the database.               |