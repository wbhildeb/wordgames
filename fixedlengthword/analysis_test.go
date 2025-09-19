package fixedlengthword_test

import (
	"testing"
	"wordgames/fixedlengthword"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCharacterFrequencyByIndex(t *testing.T) {

	t.Run("EmptyWordList", func(t *testing.T) {
		_, err := fixedlengthword.NewSimpleList([]string{})
		require.Error(t, err, "Expected error for empty word list")

		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		filtered := fixedlengthword.FilterByCharacterPosition(words, 'x', 0)
		freq := fixedlengthword.CharacterFrequencyByIndex(filtered)
		assert.Empty(t, freq, "Expected empty frequency for empty filtered list")

		_ = words
	})

	t.Run("SingleWord", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		freq := fixedlengthword.CharacterFrequencyByIndex(words)

		assert.Len(t, freq, 5, "Expected frequency matrix with 5 positions")

		for i := range freq {
			assert.Len(t, freq[i], 26, "Expected 26 characters at position %d", i)
		}

		expectedChars := []rune{'h', 'e', 'l', 'l', 'o'}
		for pos, expectedChar := range expectedChars {
			charIndex := int(expectedChar - 'a')
			assert.Equal(t, 1, freq[pos][charIndex],
				"Expected character '%c' at position %d to have frequency 1", expectedChar, pos)
		}

		lIndex := int('l' - 'a')
		assert.Equal(t, 1, freq[2][lIndex], "Expected 'l' at position 2 to have frequency 1")
		assert.Equal(t, 1, freq[3][lIndex], "Expected 'l' at position 3 to have frequency 1")
	})

	t.Run("MultipleWords", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello", "world", "helps"})
		require.NoError(t, err)

		freq := fixedlengthword.CharacterFrequencyByIndex(words)

		hIndex := int('h' - 'a')
		assert.Equal(t, 2, freq[0][hIndex], "Expected 'h' at position 0 to have frequency 2")

		eIndex := int('e' - 'a')
		assert.Equal(t, 2, freq[1][eIndex], "Expected 'e' at position 1 to have frequency 2")

		lIndex := int('l' - 'a')
		assert.Equal(t, 2, freq[2][lIndex], "Expected 'l' at position 2 to have frequency 2 (hello, helps)")
	})

	t.Run("CaseInsensitive", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"Hello", "WORLD", "hElPs"})
		require.NoError(t, err)

		freq := fixedlengthword.CharacterFrequencyByIndex(words)

		hIndex := int('h' - 'a')
		assert.Equal(t, 2, freq[0][hIndex], "Expected 'h' at position 0 to have frequency 2 (case insensitive)")
	})

	t.Run("FilteredWordList", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello", "world", "helps", "tests"})
		require.NoError(t, err)

		filtered := fixedlengthword.FilterByCharacterPosition(words, 'h', 0)
		freq := fixedlengthword.CharacterFrequencyByIndex(filtered)

		assert.Len(t, freq, 5, "Expected frequency matrix with 5 positions")

		hIndex := int('h' - 'a')
		assert.Equal(t, 2, freq[0][hIndex], "Expected 'h' at position 0 to have frequency 2 in filtered list")

		eIndex := int('e' - 'a')
		assert.Equal(t, 2, freq[1][eIndex], "Expected 'e' at position 1 to have frequency 2 in filtered list")
	})
}

func TestFilterByZeroFrequency(t *testing.T) {

	t.Run("EmptyInputs", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		emptyFreq := fixedlengthword.CharacterFrequency{}
		result := fixedlengthword.FilterByZeroFrequency(words, emptyFreq)
		assert.Equal(t, 0, result.Count(), "Expected empty result for empty frequency grid")

		_, err = fixedlengthword.NewSimpleList([]string{})
		require.Error(t, err, "Expected error for empty word list")
	})

	t.Run("NoZeroFrequencies", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"abc", "def", "aec"})
		require.NoError(t, err)

		freq := fixedlengthword.CharacterFrequencyByIndex(words)
		result := fixedlengthword.FilterByZeroFrequency(words, freq)

		assert.Equal(t, 0, result.Count(), "Expected no words when all character-positions have non-zero frequency")
	})

	t.Run("WithZeroFrequencies", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"abc", "def", "xyz"})
		require.NoError(t, err)

		referenceWords, err := fixedlengthword.NewSimpleList([]string{"abc", "def"})
		require.NoError(t, err)

		referenceFreq := fixedlengthword.CharacterFrequencyByIndex(referenceWords)

		result := fixedlengthword.FilterByZeroFrequency(words, referenceFreq)

		assert.Equal(t, 1, result.Count(), "Expected one word with zero-frequency character-positions")
		assert.Equal(t, "xyz", result.Get(0), "Expected 'xyz' to be filtered as it has characters not in reference")
	})

	t.Run("PartialMatch", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello", "world", "zebra"})
		require.NoError(t, err)

		referenceWords, err := fixedlengthword.NewSimpleList([]string{"hello", "helps"})
		require.NoError(t, err)

		referenceFreq := fixedlengthword.CharacterFrequencyByIndex(referenceWords)

		result := fixedlengthword.FilterByZeroFrequency(words, referenceFreq)

		assert.Equal(t, 2, result.Count(), "Expected words with character-positions not in reference")

		resultWords := make([]string, result.Count())
		for i := 0; i < result.Count(); i++ {
			resultWords[i] = result.Get(i)
		}

		assert.Contains(t, resultWords, "world")
		assert.Contains(t, resultWords, "zebra")
		assert.NotContains(t, resultWords, "hello")
	})

	t.Run("InvalidDimensions", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		invalidFreq := fixedlengthword.CharacterFrequency{
			{1, 2, 3},
		}

		result := fixedlengthword.FilterByZeroFrequency(words, invalidFreq)
		assert.Equal(t, 0, result.Count(), "Expected empty result for mismatched dimensions")
	})
}

func TestFilterByCharacterPosition(t *testing.T) {
	t.Run("EmptyWordList", func(t *testing.T) {
		_, err := fixedlengthword.NewSimpleList([]string{})
		require.Error(t, err, "Expected error for empty word list")

		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		result := fixedlengthword.FilterByCharacterPosition(words, 'x', 0)
		assert.Equal(t, 0, result.Count(), "Expected empty result when no words match")
	})

	t.Run("SingleMatchingWord", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello", "world", "helps"})
		require.NoError(t, err)

		result := fixedlengthword.FilterByCharacterPosition(words, 'h', 0)
		assert.Equal(t, 2, result.Count(), "Expected 2 words starting with 'h'")
		assert.Equal(t, "hello", result.Get(0))
		assert.Equal(t, "helps", result.Get(1))
	})

	t.Run("CaseInsensitive", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"Hello", "WORLD", "hElPs"})
		require.NoError(t, err)

		result := fixedlengthword.FilterByCharacterPosition(words, 'h', 0)
		assert.Equal(t, 2, result.Count(), "Expected 2 words starting with 'h' (case insensitive)")
		assert.Equal(t, "hello", result.Get(0))
		assert.Equal(t, "helps", result.Get(1))
	})

	t.Run("InvalidPosition", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		result := fixedlengthword.FilterByCharacterPosition(words, 'h', -1)
		assert.Equal(t, 0, result.Count(), "Expected empty result for negative position")

		result = fixedlengthword.FilterByCharacterPosition(words, 'h', 5)
		assert.Equal(t, 0, result.Count(), "Expected empty result for position beyond word length")
	})

	t.Run("MiddlePosition", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello", "world", "helps", "tests"})
		require.NoError(t, err)

		result := fixedlengthword.FilterByCharacterPosition(words, 'l', 2)
		assert.Equal(t, 2, result.Count(), "Expected 2 words with 'l' at position 2")
		assert.Equal(t, "hello", result.Get(0))
		assert.Equal(t, "helps", result.Get(1))
	})
}

func TestFilterByCharacterPositionWithIndex(t *testing.T) {
	t.Run("EmptyWordList", func(t *testing.T) {
		_, err := fixedlengthword.NewSimpleList([]string{})
		require.Error(t, err, "Expected error for empty word list")

		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		index := fixedlengthword.NewCharacterPositionIndex(words)
		result := fixedlengthword.FilterByCharacterPositionWithIndex(words, 'x', 0, index)
		assert.Equal(t, 0, result.Count(), "Expected empty result when no words match")
	})

	t.Run("WithIndex", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello", "world", "helps", "tests"})
		require.NoError(t, err)

		index := fixedlengthword.NewCharacterPositionIndex(words)
		result := fixedlengthword.FilterByCharacterPositionWithIndex(words, 'h', 0, index)
		assert.Equal(t, 2, result.Count(), "Expected 2 words starting with 'h'")
		assert.Equal(t, "hello", result.Get(0))
		assert.Equal(t, "helps", result.Get(1))
	})

	t.Run("NilIndex", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		result := fixedlengthword.FilterByCharacterPositionWithIndex(words, 'h', 0, nil)
		assert.Equal(t, 0, result.Count(), "Expected empty result for nil index")
	})

	t.Run("InvalidPosition", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		index := fixedlengthword.NewCharacterPositionIndex(words)
		result := fixedlengthword.FilterByCharacterPositionWithIndex(words, 'h', -1, index)
		assert.Equal(t, 0, result.Count(), "Expected empty result for negative position")
	})

	t.Run("CompareWithBasicFilter", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello", "world", "helps", "tests", "wells"})
		require.NoError(t, err)

		// Test that both methods give the same results
		basicResult := fixedlengthword.FilterByCharacterPosition(words, 'l', 2)

		index := fixedlengthword.NewCharacterPositionIndex(words)
		indexResult := fixedlengthword.FilterByCharacterPositionWithIndex(words, 'l', 2, index)

		assert.Equal(t, basicResult.Count(), indexResult.Count(), "Both methods should return same count")

		for i := 0; i < basicResult.Count(); i++ {
			assert.Equal(t, basicResult.Get(i), indexResult.Get(i), "Both methods should return same words in same order")
		}
	})
}