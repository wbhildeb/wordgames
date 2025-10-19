package fixedlengthword

import (
	"fmt"
	"strings"
)

type WordCollection struct {
	dict    *Dictionary
	indices []int
}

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

func (wc *WordCollection) Get(index int) string {
	if index < 0 || index >= len(wc.indices) {
		return ""
	}
	dictIndex := wc.indices[index]
	return wc.dict.Get(dictIndex)
}

func (wc *WordCollection) Count() int {
	return len(wc.indices)
}

func (wc *WordCollection) Length() int {
	return wc.dict.Length()
}

func (wc *WordCollection) Dictionary() *Dictionary {
	return wc.dict
}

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

func (wc *WordCollection) Words() []string {
	result := make([]string, len(wc.indices))
	for i, dictIndex := range wc.indices {
		result[i] = wc.dict.Get(dictIndex)
	}
	return result
}

func (wc *WordCollection) Indices() []int {
	result := make([]int, len(wc.indices))
	copy(result, wc.indices)
	return result
}