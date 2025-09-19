package fixedlengthword

import "strings"

type charPosKey struct {
	char     rune
	position int
}

type CharacterPositionIndex struct {
	list  List
	index map[charPosKey][]int
}

func NewCharacterPositionIndex(list List) *CharacterPositionIndex {
	index := make(map[charPosKey][]int)

	for i := 0; i < list.Count(); i++ {
		word := list.Get(i)
		for pos, char := range word {
			key := charPosKey{
				char:     char,
				position: pos,
			}
			index[key] = append(index[key], i)
		}
	}

	return &CharacterPositionIndex{
		list:  list,
		index: index,
	}
}

func (cpi *CharacterPositionIndex) FindByCharacterAtPosition(char rune, position int) []int {
	char = rune(strings.ToLower(string(char))[0])

	if position < 0 || position >= cpi.list.Length() {
		return []int{}
	}

	key := charPosKey{
		char:     char,
		position: position,
	}

	indices := cpi.index[key]
	if indices == nil {
		return []int{}
	}

	result := make([]int, len(indices))
	copy(result, indices)
	return result
}