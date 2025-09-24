package application

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/internal/infrastructure/cli"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/internal/infrastructure/wordprovider"
)

func StartInteractiveGame() {
	category := cli.ChooseCategory()
	maxattempts := cli.ChooseAttempts()
	word := []rune(wordprovider.ProvideRandomWord(category))
	guessed_letters := make([]bool, len(word))
	cli.DrawCategory(category)
	hangmen := cli.DrawHangman(maxattempts)
	curr_stage := 0
	left_letters := len(guessed_letters)
	fmt.Print("\0337")
	reader := bufio.NewReader(os.Stdin)
	var letter string
	for maxattempts > 0 && left_letters > 0 {
		fmt.Println(hangmen[curr_stage])
		cli.DrawWord(word, guessed_letters)
		for {
			fmt.Print("Введите букву: ", "\033[0K") // Используем fmt.Print вместо fmt.Println
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)
			rs := []rune(input)
			if len(rs) == 1 {
				letter = strings.ToUpper(string(rs[0]))
				fmt.Print("\033[2K\0338") // Возвращаем курсор на предыдущую строку и очищаем её
				break
			}
			fmt.Print("Пожалуйста, введите ровно одну букву.")
			fmt.Print("\033[1A\r\033[2K") // Возвращаем курсор на предыдущую строку и очищаем её
		}
		if strings.Contains(string(word), letter) {
			for index, char := range word {
				if string(char) == letter && !guessed_letters[index] {
					guessed_letters[index] = true
					left_letters--
				}
			}
		} else {
			maxattempts--
			curr_stage++
		}
	}
	fmt.Println(hangmen[curr_stage])
	cli.DrawWord(word, guessed_letters)
	if left_letters == 0 {
		fmt.Println("Поздравляем! Вы выиграли! Было загадано слово:", string(word))
	} else {
		fmt.Println("К сожалению, вы проиграли. Было загадано слово:", string(word))
	}
}
