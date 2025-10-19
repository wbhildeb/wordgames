package fixedlengthword

import (
	"testing"
)

func TestNewWordCollection(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	tests := []struct {
		name        string
		words       []string
		expectError bool
		expectCount int
	}{
		{
			name:        "valid words",
			words:       []string{"apple", "melon"},
			expectError: false,
			expectCount: 2,
		},
		{
			name:        "duplicate words",
			words:       []string{"apple", "melon", "apple"},
			expectError: false,
			expectCount: 2,
		},
		{
			name:        "empty collection",
			words:       []string{},
			expectError: false,
			expectCount: 0,
		},
		{
			name:        "word not in dictionary",
			words:       []string{"apple", "banana"},
			expectError: true,
			expectCount: 0,
		},
		{
			name:        "mixed case",
			words:       []string{"APPLE", "melon"},
			expectError: false,
			expectCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			collection, err := NewWordCollection(dict, tt.words)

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

			if collection.Count() != tt.expectCount {
				t.Errorf("expected count %d, got %d", tt.expectCount, collection.Count())
			}

			if collection.Dictionary() != dict {
				t.Error("expected collection to reference the same dictionary")
			}
		})
	}
}

func TestNewWordCollectionFromIndices(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	t.Run("valid indices", func(t *testing.T) {
		collection, err := NewWordCollectionFromIndices(dict, []int{0, 2})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if collection.Count() != 2 {
			t.Errorf("expected count 2, got %d", collection.Count())
		}

		if collection.Get(0) != "apple" {
			t.Errorf("expected 'apple', got %q", collection.Get(0))
		}

		if collection.Get(1) != "melon" {
			t.Errorf("expected 'melon', got %q", collection.Get(1))
		}
	})

	t.Run("duplicate indices", func(t *testing.T) {
		collection, err := NewWordCollectionFromIndices(dict, []int{0, 2, 0})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if collection.Count() != 2 {
			t.Errorf("expected count 2, got %d", collection.Count())
		}
	})

	t.Run("out of range index", func(t *testing.T) {
		_, err := NewWordCollectionFromIndices(dict, []int{0, 10})
		if err == nil {
			t.Error("expected error for out of range index")
		}
	})
}

func TestWordCollectionOperations(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	collection, err := NewWordCollection(dict, []string{"apple", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create word collection: %v", err)
	}

	t.Run("Get", func(t *testing.T) {
		if collection.Get(0) != "apple" {
			t.Errorf("expected 'apple', got %q", collection.Get(0))
		}
		if collection.Get(-1) != "" {
			t.Errorf("expected empty string for invalid index, got %q", collection.Get(-1))
		}
		if collection.Get(10) != "" {
			t.Errorf("expected empty string for out-of-range index, got %q", collection.Get(10))
		}
	})

	t.Run("Contains", func(t *testing.T) {
		if !collection.Contains("apple") {
			t.Error("expected Contains('apple') to be true")
		}
		if !collection.Contains("APPLE") {
			t.Error("expected Contains('APPLE') to be true")
		}
		if collection.Contains("grape") {
			t.Error("expected Contains('grape') to be false")
		}
		if collection.Contains("banana") {
			t.Error("expected Contains('banana') to be false")
		}
	})

	t.Run("IndexOf", func(t *testing.T) {
		if collection.IndexOf("melon") != 1 {
			t.Errorf("expected IndexOf('melon') to be 1, got %d", collection.IndexOf("melon"))
		}
		if collection.IndexOf("MELON") != 1 {
			t.Errorf("expected IndexOf('MELON') to be 1, got %d", collection.IndexOf("MELON"))
		}
		if collection.IndexOf("grape") != -1 {
			t.Errorf("expected IndexOf('grape') to be -1, got %d", collection.IndexOf("grape"))
		}
	})

	t.Run("Words", func(t *testing.T) {
		words := collection.Words()
		expected := []string{"apple", "melon", "peach"}

		if len(words) != len(expected) {
			t.Errorf("expected %d words, got %d", len(expected), len(words))
		}

		for i, word := range words {
			if word != expected[i] {
				t.Errorf("expected word[%d] to be %q, got %q", i, expected[i], word)
			}
		}
	})

	t.Run("Indices", func(t *testing.T) {
		indices := collection.Indices()
		expected := []int{0, 2, 3} // apple=0, melon=2, peach=3

		if len(indices) != len(expected) {
			t.Errorf("expected %d indices, got %d", len(expected), len(indices))
		}

		for i, index := range indices {
			if index != expected[i] {
				t.Errorf("expected index[%d] to be %d, got %d", i, expected[i], index)
			}
		}

		// Test that returned slice is a copy
		indices[0] = 999
		if collection.Indices()[0] == 999 {
			t.Error("Indices() should return a copy, not the original slice")
		}
	})
}