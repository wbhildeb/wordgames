package fixedlengthword

type FilterableList interface {
	List
	FilterByCharacterAtIndex(char rune, position int) FilterableList
}

type filterableListImpl struct {
	List
	index *CharacterPositionIndex
}

func NewFilterableList(list List) FilterableList {
	return &filterableListImpl{
		List:  list,
		index: NewCharacterPositionIndex(list),
	}
}

func (fl *filterableListImpl) FilterByCharacterAtIndex(char rune, position int) FilterableList {
	indices := fl.index.FindByCharacterAtPosition(char, position)
	filtered := newFilteredList(fl.List, indices)

	return &filterableListImpl{
		List:  filtered,
		index: NewCharacterPositionIndex(filtered),
	}
}