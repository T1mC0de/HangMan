package wordprovider

import (
	"math/rand"
	"sort"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw1-hangman/pkg/wordslist"
)

func ProvideCategories() []string {
	keys := make([]string, 0, len(wordslist.WordsList))
	for key := range wordslist.WordsList{
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func ProvideRandomAttempts() int {
	return rand.Intn(7) + 4
}

func ProvideRandomCategory() string {
	keys := ProvideCategories()
	return keys[rand.Intn(len(keys))]
}

func ProvideRandomWord(category string) string{
	n := len(wordslist.WordsList[category])
	return wordslist.WordsList[category][rand.Intn(n)]
}