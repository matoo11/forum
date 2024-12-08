package handlers

import (
	"fmt"
	re "regexp"
)

func IsUserNameValid(userName string) error {
	MinUsernameLength := 3
	MaxUsernameLength := 15

	if len(userName) < MinUsernameLength {
		return fmt.Errorf("username is too short")
	}
	if len(userName) > MaxUsernameLength {
		return fmt.Errorf("username is too long")
	}

	UserNameRegex := `^[a-zA-Z0-9_]+$`
	re1 := re.MustCompile(UserNameRegex)
	if re1.MatchString(userName) {
		return fmt.Errorf("username must only contain letters, numbers, and underscores")
	}
	return nil
}
