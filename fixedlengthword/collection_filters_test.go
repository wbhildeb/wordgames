package fixedlengthword

import (
	"testing"
)

func TestFilterCollectionByCharacterPosition(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	collection, err := NewWordCollection(dict, []string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create collection: %v", err)
	}

	t.Run("filter by first character", func(t *testing.T) {
		result, err := FilterCollectionByCharacterPosition(collection, 'a', 0)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if result.Count() != 1 {
			t.Errorf("expected count 1, got %d", result.Count())
		}

		if result.Get(0) != "apple" {
			t.Errorf("expected 'apple', got %q", result.Get(0))
		}
	})

	t.Run("filter by second character", func(t *testing.T) {
		result, err := FilterCollectionByCharacterPosition(collection, 'e', 1)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if result.Count() != 2 {
			t.Errorf("expected count 2, got %d", result.Count())
		}

		words := map[string]bool{}
		for i := 0; i < result.Count(); i++ {
			words[result.Get(i)] = true
		}

		if !words["melon"] || !words["peach"] {
			t.Error("expected 'melon' and 'peach' in results")
		}
	})

	t.Run("invalid position", func(t *testing.T) {
		_, err := FilterCollectionByCharacterPosition(collection, 'a', 10)
		if err == nil {
			t.Error("expected error for invalid position")
		}
	})
}

func TestFilterCollectionByFrequency(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	collection, err := NewWordCollection(dict, []string{"apple", "grape", "melon"})
	if err != nil {
		t.Fatalf("failed to create collection: %v", err)
	}

	// Create frequency grid from collection
	frequencies := CharacterFrequencyFromCollection(collection)

	// Create a collection that includes a word not in the frequency analysis
	fullCollection, err := NewWordCollection(dict, []string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create full collection: %v", err)
	}

	t.Run("filter by zero frequency", func(t *testing.T) {
		result, err := FilterCollectionByZeroFrequency(fullCollection, frequencies)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		// "peach" should be filtered out because it has characters at positions
		// that don't appear in the original collection (apple, grape, melon)
		if result.Count() != 1 {
			t.Errorf("expected count 1, got %d", result.Count())
		}

		if result.Get(0) != "peach" {
			t.Errorf("expected 'peach', got %q", result.Get(0))
		}
	})

	t.Run("filter by non-zero frequency", func(t *testing.T) {
		result, err := FilterCollectionByNonZeroFrequency(fullCollection, frequencies)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		// apple, grape, melon should all have non-zero frequencies
		if result.Count() != 3 {
			t.Errorf("expected count 3, got %d", result.Count())
		}

		words := map[string]bool{}
		for i := 0; i < result.Count(); i++ {
			words[result.Get(i)] = true
		}

		if !words["apple"] || !words["grape"] || !words["melon"] {
			t.Error("expected 'apple', 'grape', and 'melon' in results")
		}
	})
}