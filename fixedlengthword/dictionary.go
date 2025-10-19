package fixedlengthword

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Dictionary represents a collection of unique, fixed-length words.
// All words in a dictionary must be the same length and contain only alphabetic characters.
// Words are stored in lowercase and deduplicated automatically.
type Dictionary struct {
	words   []string
	wordMap map[string]int
	length  int
}

var alphaOnlyRegexp = regexp.MustCompile(`^[a-zA-Z]+$`)

// NewDictionary creates a new Dictionary from a slice of words.
// All words must be the same length and contain only alphabetic characters (a-z, A-Z).
// Words are automatically normalized to lowercase and duplicates are removed.
// Returns an error if the word list is empty, contains words of different lengths,
// or contains non-alphabetic characters.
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

// WordCollection creates a WordCollection containing all words in the dictionary.
// The returned collection references this dictionary and contains indices for all words.
func (d *Dictionary) WordCollection() (wc WordCollection) {
	wc.dict = d
	wc.indices = make([]int, len(d.words))
	for i := range len(d.words) {
		wc.indices[i] = i
	}

	return wc
}

// Get returns the word at the specified index in the dictionary.
// Returns an empty string if the index is out of range.
func (d *Dictionary) Get(index int) string {
	if index < 0 || index >= len(d.words) {
		return ""
	}
	return d.words[index]
}

// Count returns the total number of words in the dictionary.
func (d *Dictionary) Count() int {
	return len(d.words)
}

// Length returns the fixed length of words in this dictionary.
func (d *Dictionary) Length() int {
	return d.length
}

// Contains checks whether the dictionary contains the specified word.
// The word is normalized (lowercased and trimmed) before checking.
func (d *Dictionary) Contains(word string) bool {
	word = strings.ToLower(strings.TrimSpace(word))
	_, exists := d.wordMap[word]
	return exists
}

// IndexOf returns the index of the specified word in the dictionary.
// The word is normalized (lowercased and trimmed) before searching.
// Returns -1 if the word is not found.
func (d *Dictionary) IndexOf(word string) int {
	word = strings.ToLower(strings.TrimSpace(word))
	if index, exists := d.wordMap[word]; exists {
		return index
	}
	return -1
}

// Words returns a copy of all words in the dictionary as a slice.
// The returned slice is a copy and can be modified without affecting the dictionary.
func (d *Dictionary) Words() []string {
	result := make([]string, len(d.words))
	copy(result, d.words)
	return result
}

// LoadFromFile loads a dictionary from a text file with one word per line.
// Empty lines are ignored. All words must be the same length and contain only
// alphabetic characters. Words are automatically normalized and deduplicated.
// Returns an error if the file cannot be read or if the words are invalid.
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
