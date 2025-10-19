package fixedlengthword

import (
	"fmt"
	"strings"
)

func validateSameDictionary(a, b *WordCollection) error {
	if a == nil || b == nil {
		return fmt.Errorf("collections cannot be nil")
	}
	if a.dict != b.dict {
		return fmt.Errorf("collections must share the same dictionary")
	}
	return nil
}

// Union returns a new collection containing all words from both collections.
// Both collections must share the same dictionary. Duplicate words are included only once.
// Returns an error if the collections are nil or use different dictionaries.
func Union(a, b *WordCollection) (*WordCollection, error) {
	if err := validateSameDictionary(a, b); err != nil {
		return nil, err
	}

	seen := make(map[int]bool)
	var indices []int

	for _, index := range a.indices {
		if !seen[index] {
			indices = append(indices, index)
			seen[index] = true
		}
	}

	for _, index := range b.indices {
		if !seen[index] {
			indices = append(indices, index)
			seen[index] = true
		}
	}

	return &WordCollection{
		dict:    a.dict,
		indices: indices,
	}, nil
}

// Intersection returns a new collection containing only words that appear in both collections.
// Both collections must share the same dictionary.
// Returns an error if the collections are nil or use different dictionaries.
func Intersection(a, b *WordCollection) (*WordCollection, error) {
	if err := validateSameDictionary(a, b); err != nil {
		return nil, err
	}

	bSet := make(map[int]bool)
	for _, index := range b.indices {
		bSet[index] = true
	}

	var indices []int
	for _, index := range a.indices {
		if bSet[index] {
			indices = append(indices, index)
		}
	}

	return &WordCollection{
		dict:    a.dict,
		indices: indices,
	}, nil
}

// Difference returns a new collection containing words from collection a that are not in collection b.
// Both collections must share the same dictionary.
// Returns an error if the collections are nil or use different dictionaries.
func Difference(a, b *WordCollection) (*WordCollection, error) {
	if err := validateSameDictionary(a, b); err != nil {
		return nil, err
	}

	bSet := make(map[int]bool)
	for _, index := range b.indices {
		bSet[index] = true
	}

	var indices []int
	for _, index := range a.indices {
		if !bSet[index] {
			indices = append(indices, index)
		}
	}

	return &WordCollection{
		dict:    a.dict,
		indices: indices,
	}, nil
}

// AddWord returns a new collection with the specified word added.
// The word must exist in the collection's dictionary. The word is normalized
// (lowercased and trimmed) before adding. If the word is already in the collection,
// a copy of the original collection is returned.
// Returns an error if the collection is nil or if the word is not in the dictionary.
func AddWord(collection *WordCollection, word string) (*WordCollection, error) {
	if collection == nil {
		return nil, fmt.Errorf("collection cannot be nil")
	}

	word = strings.ToLower(strings.TrimSpace(word))
	dictIndex := collection.dict.IndexOf(word)
	if dictIndex == -1 {
		return nil, fmt.Errorf("word %q not found in dictionary", word)
	}

	for _, index := range collection.indices {
		if index == dictIndex {
			return &WordCollection{
				dict:    collection.dict,
				indices: collection.Indices(),
			}, nil
		}
	}

	indices := make([]int, len(collection.indices)+1)
	copy(indices, collection.indices)
	indices[len(collection.indices)] = dictIndex

	return &WordCollection{
		dict:    collection.dict,
		indices: indices,
	}, nil
}

// RemoveWord returns a new collection with the specified word removed.
// The word is normalized (lowercased and trimmed) before removal.
// If the word is not in the collection, a copy of the original collection is returned.
// Returns an error if the collection is nil.
func RemoveWord(collection *WordCollection, word string) (*WordCollection, error) {
	if collection == nil {
		return nil, fmt.Errorf("collection cannot be nil")
	}

	word = strings.ToLower(strings.TrimSpace(word))
	dictIndex := collection.dict.IndexOf(word)
	if dictIndex == -1 {
		return &WordCollection{
			dict:    collection.dict,
			indices: collection.Indices(),
		}, nil
	}

	var indices []int
	for _, index := range collection.indices {
		if index != dictIndex {
			indices = append(indices, index)
		}
	}

	return &WordCollection{
		dict:    collection.dict,
		indices: indices,
	}, nil
}