package analyzer

import "wordgames/fixedlengthword"

type WordAnalyzer interface {
	CharacterFrequencyByIndex(words fixedlengthword.List) CharacterFrequency
	FilterByZeroFrequency(words fixedlengthword.List, frequencies CharacterFrequency) fixedlengthword.List
}