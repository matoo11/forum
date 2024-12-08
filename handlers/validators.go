package handlers

import (
	"fmt"
	re "regexp"
)

func IsUserNameValid(userName string) error {
	MinUserNameLength := 3
	MaxUserNameLength := 15

	if len(userName) < MinUserNameLength {
		return fmt.Errorf("userName is too short")
	}
	if len(userName) > MaxUserNameLength {
		return fmt.Errorf("userName is too long")
	}

	UserNameRegex := `^[a-zA-Z0-9_]+$`
	re1 := re.MustCompile(UserNameRegex)
	if re1.MatchString(userName) {
		return fmt.Errorf("userName must only contain letters, numbers, and underscores")
	}
	return nil
}
