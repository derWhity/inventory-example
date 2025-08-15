package models

import (
	"fmt"
	"regexp"
	"strings"
)

// Regex for MAC addresses in 48-bit format - with bytes split by optional ":" or "-" - including a group for each byte
var macRegex = regexp.MustCompile(
	`^([0-9A-Fa-f]{2})[:\-]?([0-9A-Fa-f]{2})[:\-]?([0-9A-Fa-f]{2})[:\-]?([0-9A-Fa-f]{2})[:\-]?([0-9A-Fa-f]{2})[:\-]?([0-9A-Fa-f]{2})$`,
)

// MacAddress represents a simple MAC address that consists of 6 8-bit hex values and stored in a canonical way
// including ":"-separators
//
// When unmarshalling, strings with separators (":" and "-") or without are allowed.
type MacAddress string

func (mac *MacAddress) UnmarshalText(text []byte) error {
	match := macRegex.FindStringSubmatch(string(text))
	if len(match) == 0 {
		return fmt.Errorf("invalid MAC address: %s", string(text))
	}
	result := strings.Join(match[1:], ":")
	result = strings.ToLower(result)
	*mac = MacAddress(result)
	return nil
}

func (mac MacAddress) MarshalText() ([]byte, error) {
	return []byte(mac), nil
}
