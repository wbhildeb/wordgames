package fixedlengthword_test

import (
	"os"
	"path/filepath"
	"testing"
	"wordgames/fixedlengthword"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSimpleList(t *testing.T) {
	t.Run("ValidWords", func(t *testing.T) {
		words := []string{"hello", "world", "tests"}
		list, err := fixedlengthword.NewSimpleList(words)
		require.NoError(t, err)

		assert.Equal(t, 3, list.Count())
		assert.Equal(t, 5, list.Length())

		assert.Equal(t, "hello", list.Get(0))
		assert.Equal(t, "world", list.Get(1))
		assert.Equal(t, "tests", list.Get(2))
		assert.Equal(t, "", list.Get(3))
		assert.Equal(t, "", list.Get(-1))
	})

	t.Run("CaseInsensitive", func(t *testing.T) {
		words := []string{"Hello", "WORLD", "tEsTs"}
		list, err := fixedlengthword.NewSimpleList(words)
		require.NoError(t, err)

		assert.Equal(t, "hello", list.Get(0))
		assert.Equal(t, "world", list.Get(1))
		assert.Equal(t, "tests", list.Get(2))
	})

	t.Run("EmptyList", func(t *testing.T) {
		_, err := fixedlengthword.NewSimpleList([]string{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "word list cannot be empty")
	})

	t.Run("DifferentLengths", func(t *testing.T) {
		words := []string{"hello", "hi"}
		_, err := fixedlengthword.NewSimpleList(words)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "expected 5")
	})

	t.Run("NonAlphabetic", func(t *testing.T) {
		words := []string{"hello", "wor1d"}
		_, err := fixedlengthword.NewSimpleList(words)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "non-alphabetic characters")
	})
}

func TestCharacterPositionIndex(t *testing.T) {
	t.Run("BasicIndexing", func(t *testing.T) {
		words := []string{"hello", "world", "helps"}
		list, err := fixedlengthword.NewSimpleList(words)
		require.NoError(t, err)

		index := fixedlengthword.NewCharacterPositionIndex(list)

		indices := index.FindByCharacterAtPosition('h', 0)
		assert.Equal(t, 2, len(indices))
		assert.Contains(t, indices, 0)
		assert.Contains(t, indices, 2)

		indices = index.FindByCharacterAtPosition('e', 1)
		assert.Equal(t, 2, len(indices))
		assert.Contains(t, indices, 0)
		assert.Contains(t, indices, 2)

		indices = index.FindByCharacterAtPosition('x', 0)
		assert.Equal(t, 0, len(indices))
	})

	t.Run("InvalidPosition", func(t *testing.T) {
		words := []string{"hello"}
		list, err := fixedlengthword.NewSimpleList(words)
		require.NoError(t, err)

		index := fixedlengthword.NewCharacterPositionIndex(list)

		indices := index.FindByCharacterAtPosition('h', -1)
		assert.Equal(t, 0, len(indices))

		indices = index.FindByCharacterAtPosition('h', 5)
		assert.Equal(t, 0, len(indices))
	})
}

func TestFilterableList(t *testing.T) {
	t.Run("SingleFilter", func(t *testing.T) {
		words := []string{"hello", "world", "helps", "tests"}
		list, err := fixedlengthword.NewSimpleList(words)
		require.NoError(t, err)

		filterable := fixedlengthword.NewFilterableList(list)

		filtered := filterable.FilterByCharacterAtIndex('h', 0)
		assert.Equal(t, 2, filtered.Count())
		assert.Equal(t, 5, filtered.Length())

		assert.Equal(t, "hello", filtered.Get(0))
		assert.Equal(t, "helps", filtered.Get(1))
	})

	t.Run("ChainedFilters", func(t *testing.T) {
		words := []string{"hello", "helps", "world", "words", "tests"}
		list, err := fixedlengthword.NewSimpleList(words)
		require.NoError(t, err)

		filterable := fixedlengthword.NewFilterableList(list)

		filtered := filterable.FilterByCharacterAtIndex('h', 0).FilterByCharacterAtIndex('e', 1)
		assert.Equal(t, 2, filtered.Count())

		assert.Equal(t, "hello", filtered.Get(0))
		assert.Equal(t, "helps", filtered.Get(1))

		filtered2 := filtered.FilterByCharacterAtIndex('l', 2)
		assert.Equal(t, 2, filtered2.Count())

		assert.Equal(t, "hello", filtered2.Get(0))
		assert.Equal(t, "helps", filtered2.Get(1))
	})

	t.Run("EmptyResult", func(t *testing.T) {
		words := []string{"hello", "world"}
		list, err := fixedlengthword.NewSimpleList(words)
		require.NoError(t, err)

		filterable := fixedlengthword.NewFilterableList(list)

		filtered := filterable.FilterByCharacterAtIndex('z', 0)
		assert.Equal(t, 0, filtered.Count())
		assert.Equal(t, "", filtered.Get(0))
	})
}

func TestLoadFromFile(t *testing.T) {
	t.Run("ValidFile", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test_words.txt")

		content := "hello\nworld\ntests\n"
		err := os.WriteFile(testFile, []byte(content), 0644)
		require.NoError(t, err)

		list, err := fixedlengthword.LoadFromFile(testFile)
		require.NoError(t, err)

		assert.Equal(t, 3, list.Count())
		assert.Equal(t, 5, list.Length())
		assert.Equal(t, "hello", list.Get(0))
	})

	t.Run("NonExistentFile", func(t *testing.T) {
		_, err := fixedlengthword.LoadFromFile("nonexistent.txt")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to open file")
	})

	t.Run("EmptyLines", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test_words.txt")

		content := "hello\n\nworld\n  \ntests\n"
		err := os.WriteFile(testFile, []byte(content), 0644)
		require.NoError(t, err)

		list, err := fixedlengthword.LoadFromFile(testFile)
		require.NoError(t, err)

		assert.Equal(t, 3, list.Count())
		assert.Equal(t, "hello", list.Get(0))
		assert.Equal(t, "world", list.Get(1))
		assert.Equal(t, "tests", list.Get(2))
	})
}