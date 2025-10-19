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