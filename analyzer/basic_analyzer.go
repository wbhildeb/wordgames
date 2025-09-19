package analyzer

import "wordgames/wordlist"

type BasicAnalyzer struct{}

func NewBasicAnalyzer() *BasicAnalyzer {
	return &BasicAnalyzer{}
}

func (ba *BasicAnalyzer) CharacterFrequencyByIndex(words *wordlist.WordList) CharacterFrequency {
	if words.Count() == 0 {
		return CharacterFrequency{}
	}

	wordLength := words.WordLength()
	frequency := make(CharacterFrequency, wordLength)

	for i := range frequency {
		frequency[i] = make([]int, AlphabetSize)
	}

	wordSlice := words.Words()
	for _, word := range wordSlice {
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