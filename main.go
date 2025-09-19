package main

import (
	"fmt"
	"log"
	"strconv"
	"wordgames/analyzer"
	"wordgames/fixedlengthword"
)

func main() {
	fmt.Println("Loading Wordle word list...")
	words, err := fixedlengthword.LoadFromFile("data/wordle_words.txt")
	if err != nil {
		log.Fatalf("Failed to load word list: %v", err)
	}

	fmt.Printf("Loaded %d words of length %d\n\n", words.Count(), words.Length())

	fmt.Println("Running character frequency analysis...")
	wordAnalyzer := analyzer.NewBasicAnalyzer()
	frequencies := wordAnalyzer.CharacterFrequencyByIndex(words)

	if len(frequencies) == 0 {
		fmt.Println("No frequency data available")
		return
	}

	wordLength := len(frequencies)

	columnWidths := make([]int, wordLength)
	for pos := 0; pos < wordLength; pos++ {
		maxFreq := 0
		for _, freq := range frequencies[pos] {
			if freq > maxFreq {
				maxFreq = freq
			}
		}
		columnWidths[pos] = len(strconv.Itoa(maxFreq))
	}

	fmt.Print("   ")
	for pos := 0; pos < wordLength; pos++ {
		fmt.Printf("%*d", columnWidths[pos]+1, pos+1)
	}
	fmt.Println()

	for charIndex := 0; charIndex < 26; charIndex++ {
		char := rune('a' + charIndex)
		fmt.Printf("%c: ", char)

		for pos := 0; pos < wordLength; pos++ {
			freq := frequencies[pos][charIndex]
			fmt.Printf("%*d", columnWidths[pos]+1, freq)
		}
		fmt.Println()
	}
}