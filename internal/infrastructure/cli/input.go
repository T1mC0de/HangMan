package cli

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/internal/infrastructure/wordprovider"
)

// --- Константы сообщений ---
const (
	MessageChooseCategory = "Выберите категорию из которой будет слово или нажмите ENTER для выбора случайной категории: "
	MessageChooseAttempts = "Выберите количество попыток (от 1 до 10): "
	MessageAttemptsLeft = "Осталось попыток: "
	MessageCategoryChosen = "Тема: "
)

// --- Публичные функции ---
// ChooseCategory запрашивает у пользователя категорию и возвращает её.
func ChooseCategory() string {
	reader := bufio.NewReader(os.Stdin)

	printCategoryPrompt()

	for {
		input := strings.ToUpper(readInput(reader))
		if isValidCategory(input) {
			if (input == "") {
				input = strings.ToUpper(wordprovider.ProvideRandomCategory()) // Здесь можно заменить на реальный случайный выбор
				fmt.Print("\033[K")
			}
			fmt.Print("\033[1B")
			fmt.Print("\033[K")
			fmt.Print("\033[1B")
			fmt.Print("\033[K")
			fmt.Print("\033[1B")
			fmt.Print("\033[K")
			fmt.Print("\033[4A")
			fmt.Print("\033[K", MessageCategoryChosen, input, "\n")
			return input
		}
		fmt.Print("Некорректная категория, попробуйте снова или нажмите ENTER для выбора случайной категории.")
		fmt.Print("\nДоступные категории: ", strings.Join(wordprovider.ProvideCategories(), ", "))
		fmt.Print("\0338")
		fmt.Print("\033[K")
	}
}


func ChooseAttempts() int {
	reader := bufio.NewReader(os.Stdin)

	printAttemptsPrompt()

	for {
		input := readInput(reader)

		if attempts := parseAttempts(input); attempts > 0 {
			if input == "" {
				fmt.Print("\033[K","\0338", attempts)
			} else {
				fmt.Print("\033[K","\0338", input)
			}
			return attempts
		}
		fmt.Print("Некорректное значение, введите число от 1 до 10 или нажмите ENTER для выбора случайного количества попыток (4 - 10).")
		fmt.Print("\0338")
		fmt.Print("\033[K")
	}
}

func AttemptsLeftMessage(attempts int) {
	fmt.Print("\r\033[K")
	fmt.Print(MessageAttemptsLeft, "\0337", attempts)
}

// --- Внутренние хелперы ---

func printCategoryPrompt() {
	fmt.Print(MessageChooseCategory)
	// Сохраняем позицию курсора, выводим категории, возвращаем курсор
	fmt.Print("\0337")
	fmt.Println("\nДоступные категории:", strings.Join(wordprovider.ProvideCategories(), ", "))
	fmt.Print("\0338")
}

func printAttemptsPrompt() {
	fmt.Print(MessageChooseAttempts)
	fmt.Print("\0337")
}

func readInput(reader *bufio.Reader) string {
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	fmt.Print("\033[K")
	return input
}

func isValidCategory(input string) bool {
	if slices.Contains(wordprovider.ProvideCategories(), input) || input == "" {
		return true
	}
	return false
}

func parseAttempts(input string) int {
	switch input {
	case "1", "2", "3", "4", "5", "6", "7", "8", "9":
		return int(input[0] - '0')
	case "10":
		return 10
	case "":
		return wordprovider.ProvideRandomAttempts()
	default:
		return 0
	}
}
