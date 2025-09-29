package service

import (
	"errors"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
	"strings"
)

var (
	ErrEmptyInput = errors.New("input string is empty")
	ErrConversion = errors.New("conversion failed")
)

func morseCode(input string) (bool, error) {
	trimText := strings.TrimSpace(input)
	if trimText == "" {
		return false, ErrEmptyInput
	}

	allowedChars := ". -"
	for _, char := range trimText {
		if !strings.Contains(allowedChars, string(char)) {
			return false, nil
		}
	}

	return true, nil
}

func ConvertText(input string) (string, error) {
	if strings.TrimSpace(input) == "" {
		return "", ErrEmptyInput
	}

	isMorse, err := morseCode(input)
	if err != nil {
		return "", err
	}

	if isMorse {
		result := morse.ToText(input)
		if result == "" {
			return "", ErrConversion
		}
		return result, nil
	} else {
		result := morse.ToMorse(input)
		if result == "" {
			return "", ErrConversion
		}
		return result, nil
	}
}
