package fixedlengthword

import (
	"testing"
)

func TestCollectionOperations(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach", "lemon"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	collectionA, err := NewWordCollection(dict, []string{"apple", "grape"})
	if err != nil {
		t.Fatalf("failed to create collection A: %v", err)
	}

	collectionB, err := NewWordCollection(dict, []string{"grape", "melon"})
	if err != nil {
		t.Fatalf("failed to create collection B: %v", err)
	}

	t.Run("Union", func(t *testing.T) {
		result, err := Union(collectionA, collectionB)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		expected := map[string]bool{"apple": true, "grape": true, "melon": true}
		if result.Count() != len(expected) {
			t.Errorf("expected count %d, got %d", len(expected), result.Count())
		}

		for i := 0; i < result.Count(); i++ {
			word := result.Get(i)
			if !expected[word] {
				t.Errorf("unexpected word in union: %q", word)
			}
		}
	})

	t.Run("Intersection", func(t *testing.T) {
		result, err := Intersection(collectionA, collectionB)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if result.Count() != 1 {
			t.Errorf("expected count 1, got %d", result.Count())
		}

		if result.Get(0) != "grape" {
			t.Errorf("expected 'grape', got %q", result.Get(0))
		}
	})

	t.Run("Difference", func(t *testing.T) {
		result, err := Difference(collectionA, collectionB)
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
}

func TestAddWord(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	collection, err := NewWordCollection(dict, []string{"apple", "grape"})
	if err != nil {
		t.Fatalf("failed to create collection: %v", err)
	}

	t.Run("add valid word", func(t *testing.T) {
		result, err := AddWord(collection, "melon")
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if result.Count() != 3 {
			t.Errorf("expected count 3, got %d", result.Count())
		}

		if !result.Contains("melon") {
			t.Error("expected result to contain 'melon'")
		}

		// Original collection should be unchanged
		if collection.Count() != 2 {
			t.Error("original collection should be unchanged")
		}
	})

	t.Run("add duplicate word", func(t *testing.T) {
		result, err := AddWord(collection, "apple")
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if result.Count() != 2 {
			t.Errorf("expected count 2, got %d", result.Count())
		}
	})

	t.Run("add word not in dictionary", func(t *testing.T) {
		_, err := AddWord(collection, "banana")
		if err == nil {
			t.Error("expected error for word not in dictionary")
		}
	})
}

func TestRemoveWord(t *testing.T) {
	dict, err := NewDictionary([]string{"apple", "grape", "melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary: %v", err)
	}

	collection, err := NewWordCollection(dict, []string{"apple", "grape", "melon"})
	if err != nil {
		t.Fatalf("failed to create collection: %v", err)
	}

	t.Run("remove existing word", func(t *testing.T) {
		result, err := RemoveWord(collection, "grape")
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if result.Count() != 2 {
			t.Errorf("expected count 2, got %d", result.Count())
		}

		if result.Contains("grape") {
			t.Error("expected result to not contain 'grape'")
		}

		// Original collection should be unchanged
		if collection.Count() != 3 {
			t.Error("original collection should be unchanged")
		}
	})

	t.Run("remove non-existing word", func(t *testing.T) {
		result, err := RemoveWord(collection, "peach")
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if result.Count() != 3 {
			t.Errorf("expected count 3, got %d", result.Count())
		}
	})

	t.Run("remove word not in dictionary", func(t *testing.T) {
		result, err := RemoveWord(collection, "banana")
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}

		if result.Count() != 3 {
			t.Errorf("expected count 3, got %d", result.Count())
		}
	})
}

func TestDifferentDictionaries(t *testing.T) {
	dict1, err := NewDictionary([]string{"apple", "grape"})
	if err != nil {
		t.Fatalf("failed to create dictionary 1: %v", err)
	}

	dict2, err := NewDictionary([]string{"melon", "peach"})
	if err != nil {
		t.Fatalf("failed to create dictionary 2: %v", err)
	}

	collectionA, err := NewWordCollection(dict1, []string{"apple"})
	if err != nil {
		t.Fatalf("failed to create collection A: %v", err)
	}

	collectionB, err := NewWordCollection(dict2, []string{"melon"})
	if err != nil {
		t.Fatalf("failed to create collection B: %v", err)
	}

	t.Run("union with different dictionaries", func(t *testing.T) {
		_, err := Union(collectionA, collectionB)
		if err == nil {
			t.Error("expected error for collections with different dictionaries")
		}
	})

	t.Run("intersection with different dictionaries", func(t *testing.T) {
		_, err := Intersection(collectionA, collectionB)
		if err == nil {
			t.Error("expected error for collections with different dictionaries")
		}
	})

	t.Run("difference with different dictionaries", func(t *testing.T) {
		_, err := Difference(collectionA, collectionB)
		if err == nil {
			t.Error("expected error for collections with different dictionaries")
		}
	})
}