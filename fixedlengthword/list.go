package fixedlengthword

type List interface {
	Get(index int) string
	Count() int
	Length() int
}