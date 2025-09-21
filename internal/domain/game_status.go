package domain

import (
	"fmt"
)

const (
	ERROR_DIFFERENT_WORD_LENGTH = "длина введеного слова не совпадает с загаданным"	
	AMOUNT_OF_SETTINGS = 2
)

func GameTestWon(word []rune) string {
	message := fmt.Sprintf("%s;POS", string(word))
	return message
}

func GameTestLost(word []rune) string {
	message := fmt.Sprintf("%s;NEG", string(word))
	return message
}

