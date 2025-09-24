package main

import (
	"fmt"
	"os"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/internal/domain"
)

func main() {
	fmt.Print("\033c")
	
	switch len(os.Args){
	case 3:
		err := application.CheckLengthWord([]rune(os.Args[1]), []rune(os.Args[2]))
		if (err != nil){
			fmt.Println(err)
		}
		result, coincide := application.CheckCoincidence([]rune(os.Args[1]), []rune(os.Args[2]))
		if (coincide){
			fmt.Println(domain.GameTestWon(result))
		} else{
			fmt.Println(domain.GameTestLost(result))
		}
	case 1:
		application.StartInteractiveGame()
	default:
		fmt.Printf("Invalid number of arguments. Expected 2 or 0, got %d\n", len(os.Args)-1)
	}
}
