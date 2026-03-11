package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)
// Определяем тип текста и конвертируем его
func CheckAndConvert(text string) string {
	if isMorseCode(text) {
		return morse.ToText(text)
	} else if isCyrillic(text) {
		return morse.ToMorse(text)
	} else {
		return fmt.Sprintln("Необходимо указать кириллицу либо азбуку Морзе")
	}
}

// Проверяем на наличие символов из Азрубки Морзе
func isMorseCode(s string) bool {
	return strings.ContainsAny(s, ".-")
}

// Проверяем на кириллицу
func isCyrillic(s string) bool {
	for _, r := range s {
		if ('А' <= r && r <= 'Я') || ('а' <= r && r <= 'я') || r <= '9' {
			return true
		}
	}
	return false
}
