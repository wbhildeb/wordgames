package fixedlengthword

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type SimpleList struct {
	words  []string
	length int
}

var alphaOnlyRegex = regexp.MustCompile(`^[a-zA-Z]+$`)

func NewSimpleList(words []string) (*SimpleList, error) {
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

	return &SimpleList{
		words:  normalizedWords,
		length: wordLength,
	}, nil
}

func (sl *SimpleList) Get(index int) string {
	if index < 0 || index >= len(sl.words) {
		return ""
	}
	return sl.words[index]
}

func (sl *SimpleList) Count() int {
	return len(sl.words)
}

func (sl *SimpleList) Length() int {
	return sl.length
}

func LoadFromFile(filename string) (List, error) {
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

	return NewSimpleList(words)
}