# fixedlengthword

A Go package for working with fixed-length word dictionaries and performing advanced filtering and analysis operations. Designed for word games like Wordle, Quordle, and similar puzzles.

## Features

- Load and manage dictionaries of fixed-length words
- Efficient word collections with shared dictionary backing
- Character position filtering
- Character frequency analysis
- Set operations (union, intersection, difference)
- Filter by uncommon character positions

## Core Types

### Dictionary

A `Dictionary` represents a collection of unique, fixed-length words. All words in a dictionary must be:
- The same length
- Alphabetic characters only (a-z, case-insensitive)
- Unique (duplicates are automatically removed)

```go
type Dictionary struct {
    words   []string
    wordMap map[string]int
    length  int
}
```

### WordCollection

A `WordCollection` is a subset of words from a dictionary. Multiple collections can share the same underlying dictionary, making operations memory-efficient.

```go
type WordCollection struct {
    dict    *Dictionary
    indices []int
}
```

### CharacterFrequency

A `CharacterFrequency` is a 2D array tracking how often each letter (a-z) appears at each position in a word collection.

```go
type CharacterFrequency [][]int
```

## Loading Dictionaries

### From File

Load a word list from a text file (one word per line):

```go
dict, err := fixedlengthword.LoadFromFile("data/wordle_words.txt")
if err != nil {
    log.Fatal(err)
}
```

### From String Slice

Create a dictionary from a slice of words:

```go
words := []string{"hello", "world", "words"}
dict, err := fixedlengthword.NewDictionary(words)
if err != nil {
    log.Fatal(err)
}
```

## Working with Collections

### Create a Collection

Get a collection containing all words from a dictionary:

```go
collection := dict.WordCollection()
fmt.Printf("Count: %d, Word length: %d\n", collection.Count(), collection.Length())
```

### Access Words

```go
// Get word by index
word := collection.Get(0)

// Get all words as slice
words := collection.Words()

// Check if collection contains a word
if collection.Contains("hello") {
    fmt.Println("Found!")
}

// Get index of a word in the collection
index := collection.IndexOf("hello")
```

## Filtering Operations

### Filter by Character at Position

Find all words with a specific character at a given position:

```go
// Find all words with 'h' at position 0
filtered, err := fixedlengthword.FilterCollectionByCharacterPosition(
    collection,
    'h',
    0,
)
```

### Filter by Zero Frequency (Uncommon Characters)

Find words containing characters that don't appear at specific positions in a frequency grid. Useful for finding words with uncommon letter patterns:

```go
// Create frequency grid from known words
freq := fixedlengthword.CharacterFrequencyFromCollection(knownWords)

// Find words with uncommon character positions
uncommon, err := fixedlengthword.FilterCollectionByZeroFrequency(collection, freq)
```

### Filter by Non-Zero Frequency (Common Characters)

Find words where all character positions appear in the frequency grid:

```go
common, err := fixedlengthword.FilterCollectionByNonZeroFrequency(collection, freq)
```

## Character Frequency Analysis

Generate a frequency grid showing how often each letter appears at each position:

```go
freq := fixedlengthword.CharacterFrequencyFromCollection(collection)

// Access frequency: freq[position][charIndex]
// where charIndex = 'a' - 'a' = 0, 'b' - 'a' = 1, etc.
aFreqAtPos0 := freq[0][0]  // Frequency of 'a' at position 0
```

## Set Operations

All set operations require collections that share the same dictionary.

### Union

Combine two collections (all words from both):

```go
combined, err := fixedlengthword.Union(collection1, collection2)
```

### Intersection

Get words that appear in both collections:

```go
common, err := fixedlengthword.Intersection(collection1, collection2)
```

### Difference

Get words in the first collection but not in the second:

```go
diff, err := fixedlengthword.Difference(collection1, collection2)
```

## Modifying Collections

### Add a Word

```go
newCollection, err := fixedlengthword.AddWord(collection, "hello")
```

### Remove a Word

```go
newCollection, err := fixedlengthword.RemoveWord(collection, "hello")
```

Note: All operations return new collections; original collections are never modified.

## Complete Example

```go
package main

import (
    "fmt"
    "log"
    "wordgames/fixedlengthword"
)

func main() {
    // Load dictionary
    dict, err := fixedlengthword.LoadFromFile("data/wordle_words.txt")
    if err != nil {
        log.Fatal(err)
    }

    // Create collection
    words := dict.WordCollection()
    fmt.Printf("Loaded %d words\n", words.Count())

    // Filter by character position
    hWords, _ := fixedlengthword.FilterCollectionByCharacterPosition(&words, 'h', 0)
    fmt.Printf("Words starting with 'h': %d\n", hWords.Count())

    // Analyze character frequencies
    freq := fixedlengthword.CharacterFrequencyFromCollection(&words)

    // Find words with uncommon patterns
    uncommon, _ := fixedlengthword.FilterCollectionByZeroFrequency(&words, freq)
    fmt.Printf("Words with uncommon patterns: %d\n", uncommon.Count())

    // Combine collections
    combined, _ := fixedlengthword.Union(hWords, uncommon)
    fmt.Printf("Combined collection: %d\n", combined.Count())
}
```

## Use Cases

- **Wordle Solvers**: Filter word lists based on known character positions
- **Word Game Analysis**: Analyze letter frequency patterns
- **Puzzle Generation**: Find words with specific characteristics
- **Dictionary Management**: Efficiently work with subsets of large word lists

## API Reference

### Dictionary Methods

- `Get(index int) string` - Get word at index
- `Count() int` - Number of words in dictionary
- `Length() int` - Length of words in dictionary
- `Contains(word string) bool` - Check if word exists
- `IndexOf(word string) int` - Get dictionary index of word
- `Words() []string` - Get all words as slice
- `WordCollection() WordCollection` - Create collection with all words

### WordCollection Methods

- `Get(index int) string` - Get word at index
- `Count() int` - Number of words in collection
- `Length() int` - Length of words
- `Dictionary() *Dictionary` - Get underlying dictionary
- `Contains(word string) bool` - Check if word is in collection
- `IndexOf(word string) int` - Get collection index of word
- `Words() []string` - Get all words as slice
- `Indices() []int` - Get dictionary indices

## License

See the repository root for license information.
