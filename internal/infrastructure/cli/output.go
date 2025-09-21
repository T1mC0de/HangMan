package cli

import "fmt"

func DrawCategory(topic string){
    fmt.Println("ТЕМА:", topic)
    fmt.Print("\0337")
}

func DrawWord(word string, guessed []bool){
	for index := range []rune(word){
		if guessed[index]{
			fmt.Print(string(word[index]))
		} else{
			fmt.Print("_")
		}
		fmt.Print(" ")
	}
}
