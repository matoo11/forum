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


