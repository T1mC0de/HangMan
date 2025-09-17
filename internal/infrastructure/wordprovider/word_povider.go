// wordprovider/wordprovider.go
package wordprovider

import (
	"math/rand"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/pkg/wordslist"
)

func ProvideRandomCategory() string {
	keys := make([]string, 0, len(wordslist.WordsList))
	for key := range wordslist.WordsList{
		keys = append(keys, key)
	}
	return keys[rand.Intn(len(keys))]
}