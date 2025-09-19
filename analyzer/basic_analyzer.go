package analyzer

import "wordgames/fixedlengthword"

type BasicAnalyzer struct{}

func NewBasicAnalyzer() *BasicAnalyzer {
	return &BasicAnalyzer{}
}

func (ba *BasicAnalyzer) CharacterFrequencyByIndex(words fixedlengthword.List) CharacterFrequency {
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

func (ba *BasicAnalyzer) FilterByZeroFrequency(words fixedlengthword.List, frequencies CharacterFrequency) fixedlengthword.List {
	if words.Count() == 0 || len(frequencies) == 0 {
		return fixedlengthword.NewFilteredList(words, []int{})
	}

	wordLength := words.Length()
	if wordLength != len(frequencies) {
		return fixedlengthword.NewFilteredList(words, []int{})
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

	return fixedlengthword.NewFilteredList(words, matchingIndices)
}