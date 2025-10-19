package fixedlengthword

import (
	"testing"
)

func TestNewDictionary(t *testing.T) {
	tests := []struct {
		name        string
		words       []string
		expectError bool
		expectCount int
	}{
		{
			name:        "valid words",
			words:       []string{"apple", "grape", "melon"},
			expectError: false,
			expectCount: 3,
		},
		{
			name:        "duplicate words",
			words:       []string{"apple", "grape", "apple", "melon"},
			expectError: false,
			expectCount: 3,
		},
		{
			name:        "mixed case",
			words:       []string{"APPLE", "grape", "Melon"},
			expectError: false,
			expectCount: 3,
		},
		{
			name:        "empty list",
			words:       []string{},
			expectError: true,
			expectCount: 0,
		},
		{
			name:        "different lengths",
			words:       []string{"apple", "cat"},
			expectError: true,
			expectCount: 0,
		},
		{
			name:        "non-alphabetic",
			words:       []string{"apple", "gr@pe"},
			expectError: true,
			expectCount: 0,
		},
		{
			name:        "whitespace handling",
			words:       []string{" apple ", "grape", "  melon  "},
			expectError: false,
			expectCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dict, err := NewDictionary(tt.words)

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if dict.Count() != tt.expectCount {
				t.Errorf("expected count %d, got %d", tt.expectCount, dict.Count())
			}

			if len(tt.words) > 0 && dict.Length() != len("apple") {
				t.Errorf("expected length %d, got %d", len("apple"), dict.Length())
			}
		})
	}
}

func TestDictionaryOperations(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	t.Run("Get", func(t *testing.T) {
		if dict.Get(0) != "apple" {
			t.Errorf("expected 'apple', got %q", dict.Get(0))
		}
		if dict.Get(-1) != "" {
			t.Errorf("expected empty string for invalid index, got %q", dict.Get(-1))
		}
		if dict.Get(10) != "" {
			t.Errorf("expected empty string for out-of-range index, got %q", dict.Get(10))
		}
	})

	t.Run("Contains", func(t *testing.T) {
		if !dict.Contains("apple") {
			t.Error("expected Contains('apple') to be true")
		}
		if !dict.Contains("APPLE") {
			t.Error("expected Contains('APPLE') to be true")
		}
		if dict.Contains("banana") {
			t.Error("expected Contains('banana') to be false")
		}
	})

	t.Run("IndexOf", func(t *testing.T) {
		if dict.IndexOf("grape") != 1 {
			t.Errorf("expected IndexOf('grape') to be 1, got %d", dict.IndexOf("grape"))
		}
		if dict.IndexOf("GRAPE") != 1 {
			t.Errorf("expected IndexOf('GRAPE') to be 1, got %d", dict.IndexOf("GRAPE"))
		}
		if dict.IndexOf("banana") != -1 {
			t.Errorf("expected IndexOf('banana') to be -1, got %d", dict.IndexOf("banana"))
		}
	})

	t.Run("Words", func(t *testing.T) {
		words := dict.Words()
		expected := []string{"apple", "grape", "melon", "peach"}

		if len(words) != len(expected) {
			t.Errorf("expected %d words, got %d", len(expected), len(words))
		}

		for i, word := range words {
			if word != expected[i] {
				t.Errorf("expected word[%d] to be %q, got %q", i, expected[i], word)
			}
		}

		// Test that returned slice is a copy
		words[0] = "modified"
		if dict.Get(0) == "modified" {
			t.Error("Words() should return a copy, not the original slice")
		}
	})
}