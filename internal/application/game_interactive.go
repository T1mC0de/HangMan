package application

import (
	"fmt"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/internal/infrastructure/cli"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/internal/infrastructure/wordprovider"
)


func StartInteractiveGame() {
	category := cli.ChooseCategory()
	attempts := cli.ChooseAttempts()
	word := wordprovider.ProvideRandomWord(category)
	guessed_letters := make([]bool, len([]rune(word)))
	cli.DrawCategory(category)
	cli.DrawHangman(attempts)
	cli.DrawWord(word, guessed_letters)
	fmt.Printf("Вы выбрали категорию: %s с %d попытками.\n", category, attempts)
}