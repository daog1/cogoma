package node_types

import (
	"regexp"
	"strings"
	"unicode"
)

// splitCamelCase splits a camelCase or PascalCase string into separate words
func splitCamelCase(s string) []string {
	// Insert spaces before uppercase letters (except the first one)
	re := regexp.MustCompile(`([a-z0-9])([A-Z])`)
	s = re.ReplaceAllString(s, "${1} ${2}")
	
	// Split by spaces
	return strings.Fields(s)
}

// ToCamelCase converts a string to camelCase format
func ToCamelCase(s string) string {
	if s == "" {
		return s
	}

	// Handle snake_case and kebab-case by replacing with spaces
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")

	// Handle camelCase/PascalCase by splitting
	words := splitCamelCase(s)

	// If no words after splitting, treat as single word
	if len(words) == 0 {
		words = []string{s}
	}

	// Process each word
	for i, word := range words {
		if len(word) > 0 {
			runes := []rune(word)
			for j, r := range runes {
				if j == 0 && i > 0 {
					// First letter of words after the first should be uppercase
					runes[j] = unicode.ToUpper(r)
				} else if j == 0 && i == 0 {
					// First letter of first word should be lowercase
					runes[j] = unicode.ToLower(r)
				} else {
					// Rest of letters should be lowercase
					runes[j] = unicode.ToLower(r)
				}
			}
			words[i] = string(runes)
		}
	}

	return strings.Join(words, "")
}

// ToPascalCase converts a string to PascalCase format
func ToPascalCase(s string) string {
	if s == "" {
		return s
	}

	// Handle snake_case and kebab-case by replacing with spaces
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")

	// Handle camelCase/PascalCase by splitting
	words := splitCamelCase(s)

	// If no words after splitting, treat as single word
	if len(words) == 0 {
		words = []string{s}
	}

	// Process each word
	for i, word := range words {
		if len(word) > 0 {
			runes := []rune(word)
			for j, r := range runes {
				if j == 0 {
					// First letter of each word should be uppercase
					runes[j] = unicode.ToUpper(r)
				} else {
					// Rest of letters should be lowercase
					runes[j] = unicode.ToLower(r)
				}
			}
			words[i] = string(runes)
		}
	}

	return strings.Join(words, "")
}

// ToKebabCase converts a string to kebab-case format
func ToKebabCase(s string) string {
	if s == "" {
		return s
	}

	// Handle snake_case by replacing with spaces
	s = strings.ReplaceAll(s, "_", " ")

	// Handle camelCase/PascalCase by splitting
	words := splitCamelCase(s)

	// If no words after splitting, treat as single word
	if len(words) == 0 {
		words = []string{s}
	}

	// Convert each word to lowercase
	for i, word := range words {
		words[i] = strings.ToLower(word)
	}

	return strings.Join(words, "-")
}

// ToSnakeCase converts a string to snake_case format
func ToSnakeCase(s string) string {
	if s == "" {
		return s
	}

	// Handle kebab-case by replacing with spaces
	s = strings.ReplaceAll(s, "-", " ")

	// Handle camelCase/PascalCase by splitting
	words := splitCamelCase(s)

	// If no words after splitting, treat as single word
	if len(words) == 0 {
		words = []string{s}
	}

	// Convert each word to lowercase
	for i, word := range words {
		words[i] = strings.ToLower(word)
	}

	return strings.Join(words, "_")
}

// ToTitleCase converts a string to Title Case format
func ToTitleCase(s string) string {
	if s == "" {
		return s
	}

	// Handle snake_case and kebab-case by replacing with spaces
	s = strings.ReplaceAll(s, "-", " ")
	s = strings.ReplaceAll(s, "_", " ")

	// Handle camelCase/PascalCase by splitting
	words := splitCamelCase(s)

	// If no words after splitting, treat as single word
	if len(words) == 0 {
		words = []string{s}
	}

	// Capitalize each word
	for i, word := range words {
		if len(word) > 0 {
			runes := []rune(word)
			for j, r := range runes {
				if j == 0 {
					runes[j] = unicode.ToUpper(r)
				} else {
					runes[j] = unicode.ToLower(r)
				}
			}
			words[i] = string(runes)
		}
	}
	
	return strings.Join(words, " ")
}