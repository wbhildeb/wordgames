package wordlist

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type WordList struct {
	words      []string
	wordLength int
}

var alphaOnlyRegex = regexp.MustCompile(`^[a-zA-Z]+$`)

func NewWordList(words []string) (*WordList, error) {
	if len(words) == 0 {
		return nil, fmt.Errorf("word list cannot be empty")
	}

	normalizedWords := make([]string, len(words))
	wordLength := -1

	for i, word := range words {
		word = strings.TrimSpace(word)
		if word == "" {
			return nil, fmt.Errorf("word at index %d is empty", i)
		}

		if !alphaOnlyRegex.MatchString(word) {
			return nil, fmt.Errorf("word at index %d contains non-alphabetic characters: %q", i, word)
		}

		normalizedWord := strings.ToLower(word)

		if wordLength == -1 {
			wordLength = len(normalizedWord)
		} else if len(normalizedWord) != wordLength {
			return nil, fmt.Errorf("word at index %d has length %d, expected %d: %q", i, len(normalizedWord), wordLength, word)
		}

		normalizedWords[i] = normalizedWord
	}

	return &WordList{
		words:      normalizedWords,
		wordLength: wordLength,
	}, nil
}

func (wl *WordList) Words() []string {
	result := make([]string, len(wl.words))
	copy(result, wl.words)
	return result
}

func (wl *WordList) WordLength() int {
	return wl.wordLength
}

func (wl *WordList) Count() int {
	return len(wl.words)
}

func LoadFromFile(filename string) (*WordList, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", filename, err)
	}
	defer file.Close()

	var words []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			words = append(words, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file %s: %w", filename, err)
	}

	return NewWordList(words)
}