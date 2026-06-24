package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutoConvert(data string) (string, error) {
	data = strings.TrimSpace(data)
	if data == "" {
		return "", fmt.Errorf("пустые данные")
	}

	isMorse := strings.IndexFunc(data, func(r rune) bool {
		return r != '.' && r != '-' && r != ' '
	}) == -1

	if isMorse {
		return morse.ToText(data), nil
	}
	return morse.ToMorse(data), nil
}
