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

func TestFilterWithExactlyNCommonPositions(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	// Create frequency grid from subset: apple, grape, melon
	subset, err := NewWordCollection(dict, []string{"apple", "grape", "melon"})
	if err != nil {
		t.Fatalf("failed to create subset: %v", err)
	}
	frequencies := CharacterFrequencyFromCollection(subset)

	fullCollection, err := NewWordCollection(dict, []string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create full collection: %v", err)
	}

	t.Run("exactly 5 common positions", func(t *testing.T) {
		result, err := FilterWithExactlyNCommonPositions(fullCollection, frequencies, 5)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		// apple, grape, melon should all have 5 common positions (all from training set)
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

	t.Run("exactly 0 common positions", func(t *testing.T) {
		result, err := FilterWithExactlyNCommonPositions(fullCollection, frequencies, 0)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		// No words should have 0 common positions with this frequency grid
		if result.Count() != 0 {
			t.Errorf("expected count 0, got %d", result.Count())
		}
	})

	t.Run("invalid n negative", func(t *testing.T) {
		_, err := FilterWithExactlyNCommonPositions(fullCollection, frequencies, -1)
		if err == nil {
			t.Error("expected error for negative n")
		}
	})

	t.Run("invalid n exceeds word length", func(t *testing.T) {
		_, err := FilterWithExactlyNCommonPositions(fullCollection, frequencies, 6)
		if err == nil {
			t.Error("expected error for n > word length")
		}
	})

	t.Run("nil collection", func(t *testing.T) {
		_, err := FilterWithExactlyNCommonPositions(nil, frequencies, 3)
		if err == nil {
			t.Error("expected error for nil collection")
		}
	})
}

func TestFilterWithAtLeastNCommonPositions(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	subset, err := NewWordCollection(dict, []string{"apple", "grape", "melon"})
	if err != nil {
		t.Fatalf("failed to create subset: %v", err)
	}
	frequencies := CharacterFrequencyFromCollection(subset)

	fullCollection, err := NewWordCollection(dict, []string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create full collection: %v", err)
	}

	t.Run("at least 5 common positions", func(t *testing.T) {
		result, err := FilterWithAtLeastNCommonPositions(fullCollection, frequencies, 5)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		// Only words with all 5 positions common
		if result.Count() != 3 {
			t.Errorf("expected count 3, got %d", result.Count())
		}
	})

	t.Run("at least 1 common position", func(t *testing.T) {
		result, err := FilterWithAtLeastNCommonPositions(fullCollection, frequencies, 1)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		// All words should have at least 1 common position
		if result.Count() != 4 {
			t.Errorf("expected count 4, got %d", result.Count())
		}
	})

	t.Run("at least 0 common positions", func(t *testing.T) {
		result, err := FilterWithAtLeastNCommonPositions(fullCollection, frequencies, 0)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		// All words have at least 0
		if result.Count() != 4 {
			t.Errorf("expected count 4, got %d", result.Count())
		}
	})

	t.Run("invalid n", func(t *testing.T) {
		_, err := FilterWithAtLeastNCommonPositions(fullCollection, frequencies, -1)
		if err == nil {
			t.Error("expected error for negative n")
		}
	})
}

func TestFilterWithAtMostNCommonPositions(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	subset, err := NewWordCollection(dict, []string{"apple", "grape", "melon"})
	if err != nil {
		t.Fatalf("failed to create subset: %v", err)
	}
	frequencies := CharacterFrequencyFromCollection(subset)

	fullCollection, err := NewWordCollection(dict, []string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create full collection: %v", err)
	}

	t.Run("at most 4 common positions", func(t *testing.T) {
		result, err := FilterWithAtMostNCommonPositions(fullCollection, frequencies, 4)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		// peach should have some uncommon positions
		if result.Count() != 1 {
			t.Errorf("expected count 1, got %d", result.Count())
		}

		if result.Get(0) != "peach" {
			t.Errorf("expected 'peach', got %q", result.Get(0))
		}
	})

	t.Run("at most 5 common positions", func(t *testing.T) {
		result, err := FilterWithAtMostNCommonPositions(fullCollection, frequencies, 5)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		// All words have at most 5
		if result.Count() != 4 {
			t.Errorf("expected count 4, got %d", result.Count())
		}
	})

	t.Run("at most 0 common positions", func(t *testing.T) {
		result, err := FilterWithAtMostNCommonPositions(fullCollection, frequencies, 0)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		// No words should have 0 or fewer common positions
		if result.Count() != 0 {
			t.Errorf("expected count 0, got %d", result.Count())
		}
	})

	t.Run("invalid n", func(t *testing.T) {
		_, err := FilterWithAtMostNCommonPositions(fullCollection, frequencies, -1)
		if err == nil {
			t.Error("expected error for negative n")
		}
	})

	t.Run("mismatched frequency length", func(t *testing.T) {
		wrongFreq := make(CharacterFrequency, 3)
		for i := range wrongFreq {
			wrongFreq[i] = make([]int, AlphabetSize)
		}

		_, err := FilterWithAtMostNCommonPositions(fullCollection, wrongFreq, 3)
		if err == nil {
			t.Error("expected error for mismatched frequency length")
		}
	})
}