package handlers

import (
	"fmt"
	"net"
	re "regexp"
)

const (
	userNameRegex     = `^[a-zA-Z0-9_]+$`
	MinUserNameLength = 3
	MaxUserNameLength = 15

	emailRegex     = `^[a-zA-Z0-9.!#$%&'*+=?_-]{1,64}@([a-zA-Z0-9.-]+\.[a-zA-Z]{2,})$`
	MaxEmailLength = 254
)

// ============================================================
//                   Main Functions
// ============================================================

func IsUserNameValid(userName string) error {
	if len(userName) < MinUserNameLength {
		return fmt.Errorf("userName must be at least %d characters long", MinUserNameLength)
	}
	if len(userName) > MaxUserNameLength {
		return fmt.Errorf("userName must not exceed max length of %d characters", MaxUserNameLength)
	}

	re1 := re.MustCompile(userNameRegex)
	if re1.MatchString(userName) {
		return fmt.Errorf("userName must only contain letters, numbers, and underscores")
	}
	return nil
}

func IsEmailValid(email string) error {
	var err error

	if len(email) > MaxEmailLength {
		return fmt.Errorf("email must not exceed max length of %d characters", MaxEmailLength)
	}

	err = VerifyEmailFormat(email)
	if err != nil {
		return err
	}

	domain, err := GetEmailDomain(email)
	if err != nil {
		return err
	}

	err = VerifyDomainRecords(domain)
	if err != nil {
		return err
	}

	return nil
}

// ============================================================
//                   Helper Functions
// ============================================================

func VerifyEmailFormat(email string) error {
	re := re.MustCompile(emailRegex)
	if !re.MatchString(email) {
		return fmt.Errorf("invalid email format: %s", email)
	}
	return nil
}

func GetEmailDomain(email string) (string, error) {
	re := re.MustCompile(emailRegex)
	matches := re.FindStringSubmatch(email)
	if len(matches) < 2 {
		return "", fmt.Errorf("could not extract domain from email: %s", email)
	}
	return matches[1], nil
}

// VerifyDomainRecords checks both IP records and MX records for a given domain.
func VerifyDomainRecords(domain string) error {
	// Check IP records (IPv4 and IPv6)
	ips, err := net.LookupIP(domain)
	if err != nil {
		return fmt.Errorf("error looking up IP records for domain %s: %v", domain, err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("no IP records found for domain: %s", domain)
	}

	// Check MX records
	mxRecords, err := net.LookupMX(domain)
	if err != nil {
		return fmt.Errorf("error looking up MX records for domain %s: %v", domain, err)
	}
	if len(mxRecords) == 0 {
		return fmt.Errorf("no MX records found for domain: %s", domain)
	}

	return nil
}
