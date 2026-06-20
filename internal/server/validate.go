package server

import (
	"fmt"
	"strings"
)

// Reserved Windows device names.
var reservedNames = map[string]struct{}{
	"CON":  {},
	"PRN":  {},
	"AUX":  {},
	"NUL":  {},
	"COM1": {},
	"COM2": {},
	"COM3": {},
	"COM4": {},
	"COM5": {},
	"COM6": {},
	"COM7": {},
	"COM8": {},
	"COM9": {},
	"LPT1": {},
	"LPT2": {},
	"LPT3": {},
	"LPT4": {},
	"LPT5": {},
	"LPT6": {},
	"LPT7": {},
	"LPT8": {},
	"LPT9": {},
}

func ValidateName(name string) error {
	// Empty after trimming whitespace?

	if strings.TrimSpace(name) == ""{
		return fmt.Errorf("server name cannot be empty")
	}

	// Don't allow path separators.
	if strings.Contains(name, "/") || strings.Contains(name, "\\") {
		return fmt.Errorf("server name cannot contain path separators")
	}

	// Prevent path traversal.
	if strings.Contains(name, "..") {
		return fmt.Errorf("server name cannot contain '..'")
	}

	// Cross-platform invalid characters.
	invalid := `<>:"|?*`

	for _, r := range name {
		if strings.ContainsRune(invalid, r) {
			return fmt.Errorf("server name contains invalid character %q", r)
		}
	}

	// Windows reserved device names.
	if _, ok := reservedNames[strings.ToUpper(name)]; ok {
		return fmt.Errorf("%q is a reserved filename", name)
	}

	return nil
}
