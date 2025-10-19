package fixedlengthword

import (
	"fmt"
	"strings"
)

// FilterCollectionByCharacterPosition filters a collection to include only words
// that have the specified character at the given position.
// The character is normalized to lowercase before filtering.
// Returns an error if the collection is nil or if the position is out of range.
func FilterCollectionByCharacterPosition(collection *WordCollection, char rune, position int) (*WordCollection, error) {
	if collection == nil {
		return nil, fmt.Errorf("collection cannot be nil")
	}

	if position < 0 || position >= collection.Length() {
		return nil, fmt.Errorf("position %d out of range [0, %d)", position, collection.Length())
	}

	char = rune(strings.ToLower(string(char))[0])

	var matchingIndices []int

	for _, dictIndex := range collection.indices {
		word := collection.dict.Get(dictIndex)
		if position < len(word) {
			wordChar := rune(strings.ToLower(string(word[position]))[0])
			if wordChar == char {
				matchingIndices = append(matchingIndices, dictIndex)
			}
		}
	}

	return &WordCollection{
		dict:    collection.dict,
		indices: matchingIndices,
	}, nil
}

// countCommonPositions counts how many character positions in a word have non-zero
// frequency in the provided frequency grid.
func countCommonPositions(word string, frequencies CharacterFrequency) int {
	count := 0
	for pos, char := range word {
		if pos >= len(frequencies) {
			break
		}

		charIndex := int(char - 'a')
		if charIndex >= 0 && charIndex < AlphabetSize {
			if charIndex < len(frequencies[pos]) && frequencies[pos][charIndex] > 0 {
				count++
			}
		}
	}
	return count
}

// FilterWithExactlyNCommonPositions filters a collection to include only words
// that have exactly N character positions with non-zero frequency in the provided
// frequency grid. Returns an error if the collection is nil, if the frequency grid
// length doesn't match the word length, or if n is negative or exceeds word length.
func FilterWithExactlyNCommonPositions(collection *WordCollection, frequencies CharacterFrequency, n int) (*WordCollection, error) {
	if collection == nil {
		return nil, fmt.Errorf("collection cannot be nil")
	}

	if collection.Count() == 0 || len(frequencies) == 0 {
		return &WordCollection{
			dict:    collection.dict,
			indices: []int{},
		}, nil
	}

	wordLength := collection.Length()
	if wordLength != len(frequencies) {
		return nil, fmt.Errorf("frequency grid length %d does not match word length %d", len(frequencies), wordLength)
	}

	if n < 0 || n > wordLength {
		return nil, fmt.Errorf("n must be between 0 and %d, got %d", wordLength, n)
	}

	var matchingIndices []int

	for _, dictIndex := range collection.indices {
		word := collection.dict.Get(dictIndex)
		commonCount := countCommonPositions(word, frequencies)

		if commonCount == n {
			matchingIndices = append(matchingIndices, dictIndex)
		}
	}

	return &WordCollection{
		dict:    collection.dict,
		indices: matchingIndices,
	}, nil
}

// FilterWithAtLeastNCommonPositions filters a collection to include only words
// that have at least N character positions with non-zero frequency in the provided
// frequency grid. Returns an error if the collection is nil, if the frequency grid
// length doesn't match the word length, or if n is negative or exceeds word length.
func FilterWithAtLeastNCommonPositions(collection *WordCollection, frequencies CharacterFrequency, n int) (*WordCollection, error) {
	if collection == nil {
		return nil, fmt.Errorf("collection cannot be nil")
	}

	if collection.Count() == 0 || len(frequencies) == 0 {
		return &WordCollection{
			dict:    collection.dict,
			indices: []int{},
		}, nil
	}

	wordLength := collection.Length()
	if wordLength != len(frequencies) {
		return nil, fmt.Errorf("frequency grid length %d does not match word length %d", len(frequencies), wordLength)
	}

	if n < 0 || n > wordLength {
		return nil, fmt.Errorf("n must be between 0 and %d, got %d", wordLength, n)
	}

	var matchingIndices []int

	for _, dictIndex := range collection.indices {
		word := collection.dict.Get(dictIndex)
		commonCount := countCommonPositions(word, frequencies)

		if commonCount >= n {
			matchingIndices = append(matchingIndices, dictIndex)
		}
	}

	return &WordCollection{
		dict:    collection.dict,
		indices: matchingIndices,
	}, nil
}

// FilterWithAtMostNCommonPositions filters a collection to include only words
// that have at most N character positions with non-zero frequency in the provided
// frequency grid. Returns an error if the collection is nil, if the frequency grid
// length doesn't match the word length, or if n is negative or exceeds word length.
func FilterWithAtMostNCommonPositions(collection *WordCollection, frequencies CharacterFrequency, n int) (*WordCollection, error) {
	if collection == nil {
		return nil, fmt.Errorf("collection cannot be nil")
	}

	if collection.Count() == 0 || len(frequencies) == 0 {
		return &WordCollection{
			dict:    collection.dict,
			indices: []int{},
		}, nil
	}

	wordLength := collection.Length()
	if wordLength != len(frequencies) {
		return nil, fmt.Errorf("frequency grid length %d does not match word length %d", len(frequencies), wordLength)
	}

	if n < 0 || n > wordLength {
		return nil, fmt.Errorf("n must be between 0 and %d, got %d", wordLength, n)
	}

	var matchingIndices []int

	for _, dictIndex := range collection.indices {
		word := collection.dict.Get(dictIndex)
		commonCount := countCommonPositions(word, frequencies)

		if commonCount <= n {
			matchingIndices = append(matchingIndices, dictIndex)
		}
	}

	return &WordCollection{
		dict:    collection.dict,
		indices: matchingIndices,
	}, nil
}