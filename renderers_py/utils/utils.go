package utils

import (
	"strings"
	"unicode"
)

// CamelCase converts a string to camelCase
func CamelCase(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

// SnakeCase converts a string to snake_case
func SnakeCase(s string) string {
	var result []rune
	for i, r := range s {
		if unicode.IsUpper(r) && i > 0 {
			result = append(result, '_')
		}
		result = append(result, unicode.ToLower(r))
	}
	return string(result)
}

// PascalCase converts a string to PascalCase
func PascalCase(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// ToUpperSnakeCase converts a string to UPPER_SNAKE_CASE
func ToUpperSnakeCase(s string) string {
	return strings.ToUpper(SnakeCase(s))
}
