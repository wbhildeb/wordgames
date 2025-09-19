package fixedlengthword

import "strings"

const AlphabetSize = 26

type CharacterFrequency [][]int

func CharacterFrequencyByIndex(words List) CharacterFrequency {
	if words.Count() == 0 {
		return CharacterFrequency{}
	}

	wordLength := words.Length()
	frequency := make(CharacterFrequency, wordLength)

	for i := range frequency {
		frequency[i] = make([]int, AlphabetSize)
	}

	for i := 0; i < words.Count(); i++ {
		word := words.Get(i)
		for pos, char := range word {
			if pos < wordLength {
				charIndex := int(char - 'a')
				if charIndex >= 0 && charIndex < AlphabetSize {
					frequency[pos][charIndex]++
				}
			}
		}
	}

	return frequency
}

func FilterByZeroFrequency(words List, frequencies CharacterFrequency) List {
	if words.Count() == 0 || len(frequencies) == 0 {
		return NewFilteredList(words, []int{})
	}

	wordLength := words.Length()
	if wordLength != len(frequencies) {
		return NewFilteredList(words, []int{})
	}

	var matchingIndices []int

	for i := 0; i < words.Count(); i++ {
		word := words.Get(i)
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
			matchingIndices = append(matchingIndices, i)
		}
	}

	return NewFilteredList(words, matchingIndices)
}

func FilterByCharacterPosition(words List, char rune, position int) List {
	if words.Count() == 0 {
		return NewFilteredList(words, []int{})
	}

	wordLength := words.Length()
	if position < 0 || position >= wordLength {
		return NewFilteredList(words, []int{})
	}

	// Convert character to lowercase for case-insensitive matching
	char = rune(strings.ToLower(string(char))[0])

	var matchingIndices []int

	for i := 0; i < words.Count(); i++ {
		word := words.Get(i)
		if position < len(word) {
			wordChar := rune(strings.ToLower(string(word[position]))[0])
			if wordChar == char {
				matchingIndices = append(matchingIndices, i)
			}
		}
	}

	return NewFilteredList(words, matchingIndices)
}

func FilterByCharacterPositionWithIndex(words List, char rune, position int, index *CharacterPositionIndex) List {
	if words.Count() == 0 || index == nil {
		return NewFilteredList(words, []int{})
	}

	wordLength := words.Length()
	if position < 0 || position >= wordLength {
		return NewFilteredList(words, []int{})
	}

	indices := index.FindByCharacterAtPosition(char, position)
	return NewFilteredList(words, indices)
}