package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// 1. ConvertingTextToMorseCode автоматически определяет тип входных данных
// (текст или код Морзе) и выполняет соответствующее преобразование
// 2. возвращает ошибку, если входная строка пустая или данные не соответствуют
// ни одному формату

func ConvertingTextToMorseCode(s string) (string, error) {
	inputString := strings.TrimSpace(s)

	if inputString == "" {
		return "", fmt.Errorf("validation error: input string is empty")
	}

	// если в строке отсутствуют символы, отличные от '.','-' и ' ', считать
	// её кодом Морзе
	isMorseCode := strings.IndexFunc(inputString, func(r rune) bool {
		return r != '.' && r != '-' && r != ' '
	}) == -1

	if isMorseCode {
		result := morse.ToText(inputString)
		if result == "" {
			return "", fmt.Errorf("decoding error: data %q is not valid Morse code", inputString)
		}
		return result, nil
	}

	result := morse.ToMorse(inputString)
	if result == "" {
		return "", fmt.Errorf("failed to encode text to Morse code: invalid input %q", inputString)
	}

	return result, nil
}
