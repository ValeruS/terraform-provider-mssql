package validate

import (
	"fmt"
	"regexp"
)

func SQLIdentifier(i interface{}, k string) (warnings []string, errors []error) {
	v := i.(string)
	if !regexp.MustCompile(`^[a-zA-Z0-9_.@#$-]+( +[a-zA-Z0-9_.@#$-]+)*$`).MatchString(v) {
		errors = append(errors, fmt.Errorf(
			"invalid SQL identifier. SQL identifier allows letters, digits, spaces, @, $, #, -, . or _, and cannot start or end with a space. Got %q", v))
	}

	if 1 > len(v) {
		errors = append(errors, fmt.Errorf("%q cannot be less than 1 character: %q", k, v))
	}

	if len(v) > 128 {
		errors = append(errors, fmt.Errorf("%q cannot be longer than 128 characters: %q %d", k, v, len(v)))
	}

	return
}

func SQLIdentifierPassword(i interface{}, k string) (warnings []string, errors []error) {
	v, ok := i.(string)
	if !ok {
		errors = append(errors, fmt.Errorf("expected type of %s to be string", k))
		return
	}

	if len(v) < 8 {
		errors = append(errors, fmt.Errorf("length should equal to or greater than %d, got %d", 8, len(v)))
		return
	}

	if len(v) > 128 {
		errors = append(errors, fmt.Errorf("length should be equal to or less than %d, got %d", 128, len(v)))
		return
	}

	switch {
	case regexp.MustCompile(`^.*[a-z]+.*$`).MatchString(v) && regexp.MustCompile(`^.*[A-Z]+.*$`).MatchString(v) && regexp.MustCompile(`^.*[0-9]+.*$`).MatchString(v):
		return
	case regexp.MustCompile(`^.*[a-z]+.*$`).MatchString(v) && regexp.MustCompile(`^.*[A-Z]+.*$`).MatchString(v) && regexp.MustCompile(`^.*[\W]+.*$`).MatchString(v):
		return
	case regexp.MustCompile(`^.*[a-z]+.*$`).MatchString(v) && regexp.MustCompile(`^.*[\W]+.*$`).MatchString(v) && regexp.MustCompile(`^.*[0-9]+.*$`).MatchString(v):
		return
	case regexp.MustCompile(`^.*[A-Z]+.*$`).MatchString(v) && regexp.MustCompile(`^.*[\W]+.*$`).MatchString(v) && regexp.MustCompile(`^.*[0-9]+.*$`).MatchString(v):
		return
	default:
		errors = append(errors, fmt.Errorf("%q must contain characters from three of the categories - uppercase letters, lowercase letters, numbers and non-alphanumeric characters", k))
		return
	}
}

func SQLIdentifierPermission(i interface{}, k string) (warnings []string, errors []error) {
	v := i.(string)
	if !regexp.MustCompile(`^[A-Z]+(?: [A-Z]+)*$`).MatchString(v) {
		errors = append(errors, fmt.Errorf(
			"invalid permission. Use uppercase letters only; for multi-word permissions use a single space between words (e.g. VIEW DEFINITION). Got %q.", v))
	}

	return
}

// SQLIdentifierSID validates a security identifier, as 0x followed by hexadecimal digits
func SQLIdentifierSID(i interface{}, k string) (warnings []string, errors []error) {
	v := i.(string)
	if !regexp.MustCompile(`^0x([0-9A-Fa-f]{2})+$`).MatchString(v) {
		errors = append(errors, fmt.Errorf(
			"invalid SID. %q must be 0x followed by an even number of hexadecimal digits, such as 0x1A2B. Got %q", k, v))
	}

	return
}

// SQLIdentifierCollation validates a collation name, which holds only letters, digits and underscores
func SQLIdentifierCollation(i interface{}, k string) (warnings []string, errors []error) {
	v := i.(string)
	if !regexp.MustCompile(`^[a-zA-Z0-9_]+$`).MatchString(v) {
		errors = append(errors, fmt.Errorf(
			"invalid collation. %q must only contain letters, numbers, and underscores. Got %q", k, v))
	}

	return
}
