package analyzer

import "wordgames/fixedlengthword"

type WordAnalyzer interface {
	CharacterFrequencyByIndex(words fixedlengthword.List) CharacterFrequency
}