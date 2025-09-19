package wordlist_test

import (
	"os"
	"path/filepath"
	"testing"
	"wordgames/wordlist"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewWordList(t *testing.T) {
	t.Run("ValidWords", func(t *testing.T) {
		words := []string{"hello", "world", "tests"}
		wl, err := wordlist.NewWordList(words)
		require.NoError(t, err)

		assert.Equal(t, 3, wl.Count())
		assert.Equal(t, 5, wl.WordLength())

		result := wl.Words()
		assert.Equal(t, []string{"hello", "world", "tests"}, result)
	})

	t.Run("CaseInsensitive", func(t *testing.T) {
		words := []string{"Hello", "WORLD", "tEsTs"}
		wl, err := wordlist.NewWordList(words)
		require.NoError(t, err)

		result := wl.Words()
		assert.Equal(t, []string{"hello", "world", "tests"}, result)
	})

	t.Run("EmptyList", func(t *testing.T) {
		_, err := wordlist.NewWordList([]string{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "word list cannot be empty")
	})

	t.Run("DifferentLengths", func(t *testing.T) {
		words := []string{"hello", "hi"}
		_, err := wordlist.NewWordList(words)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "expected 5")
	})

	t.Run("NonAlphabetic", func(t *testing.T) {
		words := []string{"hello", "wor1d"}
		_, err := wordlist.NewWordList(words)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "non-alphabetic characters")
	})
}

func TestLoadFromFile(t *testing.T) {
	t.Run("ValidFile", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test_words.txt")

		content := "hello\nworld\ntests\n"
		err := os.WriteFile(testFile, []byte(content), 0644)
		require.NoError(t, err)

		wl, err := wordlist.LoadFromFile(testFile)
		require.NoError(t, err)

		assert.Equal(t, 3, wl.Count())
		assert.Equal(t, 5, wl.WordLength())
	})

	t.Run("NonExistentFile", func(t *testing.T) {
		_, err := wordlist.LoadFromFile("nonexistent.txt")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to open file")
	})

	t.Run("EmptyLines", func(t *testing.T) {
		tmpDir := t.TempDir()
		testFile := filepath.Join(tmpDir, "test_words.txt")

		content := "hello\n\nworld\n  \ntests\n"
		err := os.WriteFile(testFile, []byte(content), 0644)
		require.NoError(t, err)

		wl, err := wordlist.LoadFromFile(testFile)
		require.NoError(t, err)

		assert.Equal(t, 3, wl.Count())
		result := wl.Words()
		assert.Equal(t, []string{"hello", "world", "tests"}, result)
	})
}