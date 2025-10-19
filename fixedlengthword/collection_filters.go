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

// FilterCollectionByZeroFrequency filters a collection to include only words
// that contain at least one character at a position where the frequency is zero
// in the provided frequency grid. This is useful for finding words with uncommon
// character patterns. Returns an error if the collection is nil or if the
// frequency grid length doesn't match the word length.
func FilterCollectionByZeroFrequency(collection *WordCollection, frequencies CharacterFrequency) (*WordCollection, error) {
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

	var matchingIndices []int

	for _, dictIndex := range collection.indices {
		word := collection.dict.Get(dictIndex)
		hasZeroFreq := false

		for pos, char := range word {
			if pos >= wordLength {
				break
			}

			charIndex := int(char - 'a')
			if charIndex >= 0 && charIndex < AlphabetSize {
				if pos < len(frequencies) && charIndex < len(frequencies[pos]) {
					if frequencies[pos][charIndex] == 0 {
						hasZeroFreq = true
						break
					}
				}
			}
		}

		if hasZeroFreq {
			matchingIndices = append(matchingIndices, dictIndex)
		}
	}

	return &WordCollection{
		dict:    collection.dict,
		indices: matchingIndices,
	}, nil
}

// FilterCollectionByNonZeroFrequency filters a collection to include only words
// where all characters appear at positions with non-zero frequency in the provided
// frequency grid. This is useful for finding words with common character patterns.
// Returns an error if the collection is nil or if the frequency grid length
// doesn't match the word length.
func FilterCollectionByNonZeroFrequency(collection *WordCollection, frequencies CharacterFrequency) (*WordCollection, error) {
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

	var matchingIndices []int

	for _, dictIndex := range collection.indices {
		word := collection.dict.Get(dictIndex)
		hasZeroFreq := false

		for pos, char := range word {
			if pos >= wordLength {
				break
			}

			charIndex := int(char - 'a')
			if charIndex >= 0 && charIndex < AlphabetSize {
				if pos < len(frequencies) && charIndex < len(frequencies[pos]) {
					if frequencies[pos][charIndex] == 0 {
						hasZeroFreq = true
						break
					}
				}
			}
		}

		if !hasZeroFreq {
			matchingIndices = append(matchingIndices, dictIndex)
		}
	}

	return &WordCollection{
		dict:    collection.dict,
		indices: matchingIndices,
	}, nil
}