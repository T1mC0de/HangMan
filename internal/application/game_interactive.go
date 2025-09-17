package application

import (
	"fmt"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/internal/infrastructure/cli"
)


func StartInteractiveGame() {
	category := cli.ChooseCategory()
	attempts := cli.ChooseAttempts()
	
	fmt.Printf("Вы выбрали категорию: %s с %d попытками.\n", category, attempts)
}