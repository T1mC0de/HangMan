package application

import (
	"fmt"
	"testing"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/internal/domain"
)


func TestCheckLengthWord(t *testing.T){
	tests := []struct {
		name string
		word []rune
		guess []rune
		expected error
	}{
		{
			name: "одинаковая длина",
			word: []rune("слово"),
			guess: []rune("дрова"),
			expected: nil,
		},
		{
			name: "разная длина",
			word: []rune("слово"),
			guess: []rune("длинное_слово"),
			expected: fmt.Errorf(domain.ERROR_DIFFERENT_WORD_LENGTH),
		},
		{
			name: "пустое слово",
			word: []rune(""),
			guess: []rune(""),
			expected: nil,
		},
	}

	for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := CheckLengthWord(tt.word, tt.guess)
            if !((result == nil && tt.expected == nil) || (result != nil && tt.expected != nil)) {
                t.Errorf("Ожидалось: %s, получено: %s", tt.expected, result)
            } 
        })
    }
}