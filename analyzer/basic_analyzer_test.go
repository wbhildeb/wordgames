package analyzer_test

import (
	"testing"
	"wordgames/analyzer"
	"wordgames/fixedlengthword"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBasicAnalyzer_CharacterFrequencyByIndex(t *testing.T) {
	analyzerInstance := analyzer.NewBasicAnalyzer()

	t.Run("EmptyWordList", func(t *testing.T) {
		_, err := fixedlengthword.NewSimpleList([]string{})
		require.Error(t, err, "Expected error for empty word list")

		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		filterable := fixedlengthword.NewFilterableList(words)
		filtered := filterable.FilterByCharacterAtIndex('x', 0)
		freq := analyzerInstance.CharacterFrequencyByIndex(filtered)
		assert.Empty(t, freq, "Expected empty frequency for empty filtered list")

		_ = words
	})

	t.Run("SingleWord", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		freq := analyzerInstance.CharacterFrequencyByIndex(words)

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

		freq := analyzerInstance.CharacterFrequencyByIndex(words)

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

		freq := analyzerInstance.CharacterFrequencyByIndex(words)

		hIndex := int('h' - 'a')
		assert.Equal(t, 2, freq[0][hIndex], "Expected 'h' at position 0 to have frequency 2 (case insensitive)")
	})

	t.Run("FilteredWordList", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello", "world", "helps", "tests"})
		require.NoError(t, err)

		filterable := fixedlengthword.NewFilterableList(words)
		filtered := filterable.FilterByCharacterAtIndex('h', 0)
		freq := analyzerInstance.CharacterFrequencyByIndex(filtered)

		assert.Len(t, freq, 5, "Expected frequency matrix with 5 positions")

		hIndex := int('h' - 'a')
		assert.Equal(t, 2, freq[0][hIndex], "Expected 'h' at position 0 to have frequency 2 in filtered list")

		eIndex := int('e' - 'a')
		assert.Equal(t, 2, freq[1][eIndex], "Expected 'e' at position 1 to have frequency 2 in filtered list")
	})
}

func TestBasicAnalyzer_FilterByZeroFrequency(t *testing.T) {
	analyzerInstance := analyzer.NewBasicAnalyzer()

	t.Run("EmptyInputs", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello"})
		require.NoError(t, err)

		emptyFreq := analyzer.CharacterFrequency{}
		result := analyzerInstance.FilterByZeroFrequency(words, emptyFreq)
		assert.Equal(t, 0, result.Count(), "Expected empty result for empty frequency grid")

		_, err = fixedlengthword.NewSimpleList([]string{})
		require.Error(t, err, "Expected error for empty word list")
	})

	t.Run("NoZeroFrequencies", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"abc", "def", "aec"})
		require.NoError(t, err)

		freq := analyzerInstance.CharacterFrequencyByIndex(words)
		result := analyzerInstance.FilterByZeroFrequency(words, freq)

		assert.Equal(t, 0, result.Count(), "Expected no words when all character-positions have non-zero frequency")
	})

	t.Run("WithZeroFrequencies", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"abc", "def", "xyz"})
		require.NoError(t, err)

		referenceWords, err := fixedlengthword.NewSimpleList([]string{"abc", "def"})
		require.NoError(t, err)

		referenceFreq := analyzerInstance.CharacterFrequencyByIndex(referenceWords)

		result := analyzerInstance.FilterByZeroFrequency(words, referenceFreq)

		assert.Equal(t, 1, result.Count(), "Expected one word with zero-frequency character-positions")
		assert.Equal(t, "xyz", result.Get(0), "Expected 'xyz' to be filtered as it has characters not in reference")
	})

	t.Run("PartialMatch", func(t *testing.T) {
		words, err := fixedlengthword.NewSimpleList([]string{"hello", "world", "zebra"})
		require.NoError(t, err)

		referenceWords, err := fixedlengthword.NewSimpleList([]string{"hello", "helps"})
		require.NoError(t, err)

		referenceFreq := analyzerInstance.CharacterFrequencyByIndex(referenceWords)

		result := analyzerInstance.FilterByZeroFrequency(words, referenceFreq)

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

		invalidFreq := analyzer.CharacterFrequency{
			{1, 2, 3},
		}

		result := analyzerInstance.FilterByZeroFrequency(words, invalidFreq)
		assert.Equal(t, 0, result.Count(), "Expected empty result for mismatched dimensions")
	})
}
