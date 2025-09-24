package cli

import (
	"fmt"
)

func DrawCategory(topic string){
    fmt.Println("ТЕМА:", topic)
    fmt.Print("\0337")
}

func DrawWord(word []rune, guessed []bool){
	for index, letter := range word{
		if guessed[index]{
			fmt.Print(string(letter))
		} else{
			fmt.Print("_")
		}
		fmt.Print(" ")
	}
	fmt.Print("\n")
}
