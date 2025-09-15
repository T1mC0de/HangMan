package domain

import (
    "testing"
)

func TestGameTestWon(t *testing.T) {
    tests := []struct {
        name     string
        input    []rune
        expected string
    }{
        {
            name:     "обычное слово",
            input:    []rune("слово"),
            expected: "слово;POS",
        },
        {
            name:     "пустая строка",
            input:    []rune(""),
            expected: ";POS",
        },
		{
            name:     "слово с заглавными буквами",
            input:    []rune("СлОвО"),
            expected: "СлОвО;POS",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := GameTestWon(tt.input)
            if result != tt.expected {
                t.Errorf("Ожидалось: %s, получено: %s", tt.expected, result)
            }
        })
    }
}

func TestGameTestLost(t *testing.T) {
    tests := []struct {
        name     string
        input    []rune
        expected string
    }{
        {
            name:     "обычное слово",
            input:    []rune("слово"),
            expected: "слово;NEG",
        },
        {
            name:     "пустая строка",
            input:    []rune(""),
            expected: ";NEG",
        },
				{
            name:     "слово с заглавными буквами",
            input:    []rune("СлОвО"),
            expected: "СлОвО;NEG",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := GameTestLost(tt.input)
            if result != tt.expected {
                t.Errorf("Ожидалось: %s, получено: %s", tt.expected, result)
            }
        })
    }
}