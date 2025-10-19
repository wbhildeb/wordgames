package fixedlengthword

// AlphabetSize is the number of letters in the English alphabet (a-z).
const AlphabetSize = 26

// CharacterFrequency represents the frequency of each character (a-z) at each position
// in a collection of fixed-length words. It is a 2D slice where the first dimension
// represents word positions and the second dimension represents character indices (0='a', 25='z').
type CharacterFrequency [][]int

// CharacterFrequencyFromCollection calculates character frequency statistics for a word collection.
// For each position in the words, it counts how many times each letter appears.
// Returns an empty CharacterFrequency if the collection is nil or empty.
func CharacterFrequencyFromCollection(collection *WordCollection) CharacterFrequency {
	if collection == nil || collection.Count() == 0 {
		return CharacterFrequency{}
	}

	wordLength := collection.Length()
	frequency := make(CharacterFrequency, wordLength)

	for i := range frequency {
		frequency[i] = make([]int, AlphabetSize)
	}

	for i := 0; i < collection.Count(); i++ {
		word := collection.Get(i)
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