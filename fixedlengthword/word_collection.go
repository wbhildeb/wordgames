package fixedlengthword

import (
	"fmt"
	"strings"
)

// WordCollection represents a subset of words from a Dictionary.
// Multiple collections can share the same underlying dictionary, making
// operations memory-efficient. Collections store only indices into the dictionary.
type WordCollection struct {
	dict    *Dictionary
	indices []int
}

// NewWordCollection creates a new WordCollection from a dictionary and a list of words.
// All words must exist in the provided dictionary. Words are automatically normalized
// (lowercased and trimmed) and duplicates are removed. Returns an error if the dictionary
// is nil or if any word is not found in the dictionary.
func NewWordCollection(dict *Dictionary, words []string) (*WordCollection, error) {
	if dict == nil {
		return nil, fmt.Errorf("dictionary cannot be nil")
	}

	if len(words) == 0 {
		return &WordCollection{
			dict:    dict,
			indices: []int{},
		}, nil
	}

	indices := make([]int, 0, len(words))
	seen := make(map[int]bool)

	for _, word := range words {
		word = strings.ToLower(strings.TrimSpace(word))
		if word == "" {
			continue
		}

		index := dict.IndexOf(word)
		if index == -1 {
			return nil, fmt.Errorf("word %q not found in dictionary", word)
		}

		if !seen[index] {
			indices = append(indices, index)
			seen[index] = true
		}
	}

	return &WordCollection{
		dict:    dict,
		indices: indices,
	}, nil
}

// NewWordCollectionFromIndices creates a new WordCollection from a dictionary and dictionary indices.
// The indices must be valid dictionary indices. Duplicates are automatically removed.
// Returns an error if the dictionary is nil or if any index is out of range.
func NewWordCollectionFromIndices(dict *Dictionary, indices []int) (*WordCollection, error) {
	if dict == nil {
		return nil, fmt.Errorf("dictionary cannot be nil")
	}

	uniqueIndices := make([]int, 0, len(indices))
	seen := make(map[int]bool)

	for _, index := range indices {
		if index < 0 || index >= dict.Count() {
			return nil, fmt.Errorf("index %d out of range [0, %d)", index, dict.Count())
		}

		if !seen[index] {
			uniqueIndices = append(uniqueIndices, index)
			seen[index] = true
		}
	}

	return &WordCollection{
		dict:    dict,
		indices: uniqueIndices,
	}, nil
}

// Get returns the word at the specified index in the collection.
// Returns an empty string if the index is out of range.
func (wc *WordCollection) Get(index int) string {
	if index < 0 || index >= len(wc.indices) {
		return ""
	}
	dictIndex := wc.indices[index]
	return wc.dict.Get(dictIndex)
}

// Count returns the number of words in the collection.
func (wc *WordCollection) Count() int {
	return len(wc.indices)
}

// Length returns the fixed length of words in the collection.
// This is the same as the length of words in the underlying dictionary.
func (wc *WordCollection) Length() int {
	return wc.dict.Length()
}

// Dictionary returns the underlying dictionary that this collection references.
func (wc *WordCollection) Dictionary() *Dictionary {
	return wc.dict
}

// Contains checks whether the collection contains the specified word.
// The word is normalized (lowercased and trimmed) before checking.
func (wc *WordCollection) Contains(word string) bool {
	word = strings.ToLower(strings.TrimSpace(word))
	dictIndex := wc.dict.IndexOf(word)
	if dictIndex == -1 {
		return false
	}

	for _, index := range wc.indices {
		if index == dictIndex {
			return true
		}
	}
	return false
}

// IndexOf returns the index of the specified word in the collection.
// The word is normalized (lowercased and trimmed) before searching.
// Returns -1 if the word is not found in the collection.
func (wc *WordCollection) IndexOf(word string) int {
	word = strings.ToLower(strings.TrimSpace(word))
	dictIndex := wc.dict.IndexOf(word)
	if dictIndex == -1 {
		return -1
	}

	for i, index := range wc.indices {
		if index == dictIndex {
			return i
		}
	}
	return -1
}

// Words returns all words in the collection as a slice.
// The returned slice is a new slice and can be modified without affecting the collection.
func (wc *WordCollection) Words() []string {
	result := make([]string, len(wc.indices))
	for i, dictIndex := range wc.indices {
		result[i] = wc.dict.Get(dictIndex)
	}
	return result
}

// Indices returns a copy of the dictionary indices used by this collection.
// The returned slice is a copy and can be modified without affecting the collection.
func (wc *WordCollection) Indices() []int {
	result := make([]int, len(wc.indices))
	copy(result, wc.indices)
	return result
}