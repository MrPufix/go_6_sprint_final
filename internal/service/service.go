package service

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertMorse(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("empty string")
	}

	if isMorse(s) {
		return morse.ToText(s), nil
	} else {
		return morse.ToMorse(s), nil
	}
}

func isMorse(s string) bool {
	for _, r := range s {
		if r != '-' && r != '.' && !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}
