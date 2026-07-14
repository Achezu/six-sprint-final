package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrInput = errors.New("некорректный ввод")

func ConvertAuto(input string) (string, error) {
	input = strings.TrimSpace(input)

	if input == "" {
		return "", ErrInput
	}
	isMorse := true

	for _, ch := range input {
		if ch != '.' && ch != '-' && ch != ' ' {
			isMorse = false
			break
		}
	}

	if isMorse {
		return morse.ToText(input), nil
	}
	return morse.ToMorse(input), nil
}
