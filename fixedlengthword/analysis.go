package fixedlengthword

const AlphabetSize = 26

type CharacterFrequency [][]int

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