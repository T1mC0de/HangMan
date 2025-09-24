package cli

import (
	"fmt"
)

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
