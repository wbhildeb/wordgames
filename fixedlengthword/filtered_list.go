package fixedlengthword

type filteredList struct {
	underlying List
	indices    []int
}

func newFilteredList(underlying List, indices []int) *filteredList {
	return &filteredList{
		underlying: underlying,
		indices:    indices,
	}
}

func (fl *filteredList) Get(index int) string {
	if index < 0 || index >= len(fl.indices) {
		return ""
	}
	actualIndex := fl.indices[index]
	return fl.underlying.Get(actualIndex)
}

func (fl *filteredList) Count() int {
	return len(fl.indices)
}

func (fl *filteredList) Length() int {
	return fl.underlying.Length()
}

func NewFilteredList(underlying List, indices []int) List {
	return newFilteredList(underlying, indices)
}