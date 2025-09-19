package analyzer

import "wordgames/wordlist"

type WordAnalyzer interface {
	CharacterFrequencyByIndex(words *wordlist.WordList) CharacterFrequency
}