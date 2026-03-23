package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func ConvertTextToMorseCodeOrViceVersa(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("empty input text")
	}

	if isMorseCode(text) {
		return morse.ToText(text), nil
	}

	return morse.ToMorse(text), nil
}

func isMorseCode(text string) bool {
	for _, ch := range strings.TrimSpace(text) {
		if ch != '.' && ch != '-' && ch != ' ' {
			return false
		}
	}
	return true
}
