package application

import (
	"fmt"
	"unicode"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/internal/domain"
)

func CheckLengthWord(word []rune, guess []rune) error {
	if len(word) != len(guess) {
		return fmt.Errorf(domain.ERROR_DIFFERENT_WORD_LENGTH)
	}
	return nil
}

func CheckCoincidence(word []rune, guess []rune) ([]rune, bool) {
	result := make([]rune, len(word))
	coincide := true
	for index := range word {
		if unicode.ToLower(word[index]) != unicode.ToLower(guess[index]) {
			coincide = false
			result[index] = '*'
		} else{
			result[index] = unicode.ToLower(word[index])
		}
	}
	return result, coincide;
}