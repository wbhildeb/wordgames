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