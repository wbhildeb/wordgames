package fixedlengthword

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type Dictionary struct {
	words   []string
	wordMap map[string]int
	length  int
}

var alphaOnlyRegexp = regexp.MustCompile(`^[a-zA-Z]+$`)

func NewDictionary(words []string) (*Dictionary, error) {
	if len(words) == 0 {
		return nil, fmt.Errorf("word list cannot be empty")
	}

	wordMap := make(map[string]int)
	normalizedWords := make([]string, 0, len(words))
	wordLength := -1

	for _, word := range words {
		word = strings.TrimSpace(word)
		if word == "" {
			continue
		}

		if !alphaOnlyRegexp.MatchString(word) {
			return nil, fmt.Errorf("word contains non-alphabetic characters: %q", word)
		}

		normalizedWord := strings.ToLower(word)

		if wordLength == -1 {
			wordLength = len(normalizedWord)
		} else if len(normalizedWord) != wordLength {
			return nil, fmt.Errorf("word has length %d, expected %d: %q", len(normalizedWord), wordLength, word)
		}

		if _, exists := wordMap[normalizedWord]; exists {
			continue
		}

		wordMap[normalizedWord] = len(normalizedWords)
		normalizedWords = append(normalizedWords, normalizedWord)
	}

	if len(normalizedWords) == 0 {
		return nil, fmt.Errorf("no valid words found")
	}

	return &Dictionary{
		words:   normalizedWords,
		wordMap: wordMap,
		length:  wordLength,
	}, nil
}

func (d *Dictionary) WordCollection() (wc WordCollection) {
	wc.dict = d
	wc.indices = make([]int, len(d.words))
	for i := range len(d.words) {
		wc.indices[i] = i
	}

	return wc
}

func (d *Dictionary) Get(index int) string {
	if index < 0 || index >= len(d.words) {
		return ""
	}
	return d.words[index]
}

func (d *Dictionary) Count() int {
	return len(d.words)
}

func (d *Dictionary) Length() int {
	return d.length
}

func (d *Dictionary) Contains(word string) bool {
	word = strings.ToLower(strings.TrimSpace(word))
	_, exists := d.wordMap[word]
	return exists
}

func (d *Dictionary) IndexOf(word string) int {
	word = strings.ToLower(strings.TrimSpace(word))
	if index, exists := d.wordMap[word]; exists {
		return index
	}
	return -1
}

func (d *Dictionary) Words() []string {
	result := make([]string, len(d.words))
	copy(result, d.words)
	return result
}

func LoadFromFile(filename string) (*Dictionary, error) {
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

	return NewDictionary(words)
}
