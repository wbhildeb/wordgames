package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"wordgames/fixedlengthword"
)

type CLI struct {
	collections map[string]*fixedlengthword.WordCollection
	freqGrids   map[string]fixedlengthword.CharacterFrequency
}

func NewCLI() *CLI {
	fmt.Println("Loading default Wordle word list...")
	dict, err := fixedlengthword.LoadFromFile("data/wordle_words.txt")
	if err != nil {
		log.Fatalf("Failed to load word list: %v", err)
	}

	collection := dict.WordCollection()
	fmt.Printf("Loaded %d words of length %d as 'wordle'\n", collection.Count(), collection.Length())

	return &CLI{
		collections: map[string]*fixedlengthword.WordCollection{
			"wordle": &collection,
		},
		freqGrids: make(map[string]fixedlengthword.CharacterFrequency),
	}
}

func (c *CLI) printHelp() {
	fmt.Println("\nAvailable commands:")
	fmt.Println("  Loading:")
	fmt.Println("    load <filepath> into <varname>                           - Load word list from file")
	fmt.Println("\n  Filtering:")
	fmt.Println("    filter <wordlist> by <char> at <index> as <varname>     - Filter by character at position")
	fmt.Println("    filter <wordlist> by exactly <n> common <freqgrid> as <varname>  - Words with exactly N common positions")
	fmt.Println("    filter <wordlist> by atleast <n> common <freqgrid> as <varname>  - Words with at least N common positions")
	fmt.Println("    filter <wordlist> by atmost <n> common <freqgrid> as <varname>   - Words with at most N common positions")
	fmt.Println("\n  Set Operations:")
	fmt.Println("    union <coll1> <coll2> as <varname>                       - Union of two collections")
	fmt.Println("    intersect <coll1> <coll2> as <varname>                   - Intersection of two collections")
	fmt.Println("    diff <coll1> <coll2> as <varname>                        - Difference (coll1 - coll2)")
	fmt.Println("\n  Word Operations:")
	fmt.Println("    add <word> to <collection> as <varname>                  - Add word to collection")
	fmt.Println("    remove <word> from <collection> as <varname>             - Remove word from collection")
	fmt.Println("\n  Creation:")
	fmt.Println("    empty from <collection> as <varname>                     - Create empty collection from same dictionary")
	fmt.Println("    emptyfreq <length> as <varname>                          - Create empty frequency grid")
	fmt.Println("    freq <wordlist> as <varname>                             - Create frequency grid from collection")
	fmt.Println("\n  Display:")
	fmt.Println("    show <varname>                                           - Display word list or frequency grid")
	fmt.Println("    vars                                                     - List all variables")
	fmt.Println("\n  Other:")
	fmt.Println("    help                                                     - Show this help")
	fmt.Println("    exit                                                     - Exit the program")
	fmt.Println("\nExamples:")
	fmt.Println("  load words.txt into mywords")
	fmt.Println("  filter wordle by h at 0 as hwords")
	fmt.Println("  freq wordle as wordlefreq")
	fmt.Println("  filter wordle by exactly 5 common wordlefreq as allcommon")
	fmt.Println("  filter wordle by atleast 3 common wordlefreq as mostly")
	fmt.Println("  filter wordle by atmost 4 common wordlefreq as hasuncommon")
	fmt.Println("  union hwords wordle as combined")
	fmt.Println("  add hello to hwords as newhwords")
	fmt.Println("  empty from wordle as mycollection")
	fmt.Println("  emptyfreq 5 as myfreq")
	fmt.Println("  show hwords")
}

func (c *CLI) printVars() {
	fmt.Println("\nWord Collections:")
	for name, collection := range c.collections {
		fmt.Printf("  %s: %d words (length %d)\n", name, collection.Count(), collection.Length())
	}

	fmt.Println("\nFrequency Grids:")
	for name := range c.freqGrids {
		fmt.Printf("  %s\n", name)
	}
}

// Command: load <filepath> into <varname>
func (c *CLI) handleLoad(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 4 || parts[2] != "into" {
		return fmt.Errorf("invalid load syntax. Use: load <filepath> into <varname>")
	}

	filepath := parts[1]
	varname := parts[3]

	if !isValidVarName(varname) {
		return fmt.Errorf("invalid variable name: %s", varname)
	}

	dict, err := fixedlengthword.LoadFromFile(filepath)
	if err != nil {
		return fmt.Errorf("failed to load file: %v", err)
	}

	collection := dict.WordCollection()
	c.collections[varname] = &collection
	fmt.Printf("Loaded %d words of length %d into variable '%s'\n", collection.Count(), collection.Length(), varname)
	return nil
}

// Command: filter <wordlist> by <char> at <index> as <varname>
// Command: filter <wordlist> by {exactly|atleast|atmost} <n> common <freqgrid> as <varname>
func (c *CLI) handleFilter(input string) error {
	parts := strings.Fields(input)
	if len(parts) < 6 {
		return fmt.Errorf("invalid filter syntax")
	}

	collectionName := parts[1]
	if parts[2] != "by" {
		return fmt.Errorf("invalid filter syntax. Expected 'by' after collection name")
	}

	collection, exists := c.collections[collectionName]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", collectionName)
	}

	// Check for N-based common position filtering
	if parts[3] == "exactly" || parts[3] == "atleast" || parts[3] == "atmost" {
		// filter <wordlist> by {exactly|atleast|atmost} <n> common <freqgrid> as <varname>
		if len(parts) != 9 || parts[5] != "common" || parts[7] != "as" {
			return fmt.Errorf("invalid common filter syntax. Use: filter <wordlist> by {exactly|atleast|atmost} <n> common <freqgrid> as <varname>")
		}

		comparison := parts[3]
		nStr := parts[4]
		freqgridName := parts[6]
		newVarName := parts[8]

		if !isValidVarName(newVarName) {
			return fmt.Errorf("invalid variable name: %s", newVarName)
		}

		n, err := strconv.Atoi(nStr)
		if err != nil {
			return fmt.Errorf("invalid n value: %s", nStr)
		}

		freqgrid, exists := c.freqGrids[freqgridName]
		if !exists {
			return fmt.Errorf("frequency grid '%s' does not exist", freqgridName)
		}

		var filtered *fixedlengthword.WordCollection
		switch comparison {
		case "exactly":
			filtered, err = fixedlengthword.FilterWithExactlyNCommonPositions(collection, freqgrid, n)
		case "atleast":
			filtered, err = fixedlengthword.FilterWithAtLeastNCommonPositions(collection, freqgrid, n)
		case "atmost":
			filtered, err = fixedlengthword.FilterWithAtMostNCommonPositions(collection, freqgrid, n)
		}

		if err != nil {
			return fmt.Errorf("filter failed: %v", err)
		}

		c.collections[newVarName] = filtered
		fmt.Printf("Filtered '%s' by %s %d common positions from '%s' → '%s' (%d words)\n",
			collectionName, comparison, n, freqgridName, newVarName, filtered.Count())
		return nil
	} else {
		// filter <wordlist> by <char> at <index> as <varname>
		if len(parts) != 8 || parts[4] != "at" || parts[6] != "as" {
			return fmt.Errorf("invalid character filter syntax. Use: filter <wordlist> by <char> at <index> as <varname>")
		}

		charStr := parts[3]
		indexStr := parts[5]
		newVarName := parts[7]

		if len(charStr) != 1 {
			return fmt.Errorf("character must be a single letter")
		}
		char := rune(strings.ToLower(charStr)[0])

		if !isValidVarName(newVarName) {
			return fmt.Errorf("invalid variable name: %s", newVarName)
		}

		index, err := strconv.Atoi(indexStr)
		if err != nil {
			return fmt.Errorf("invalid index: %s", indexStr)
		}

		filtered, err := fixedlengthword.FilterCollectionByCharacterPosition(collection, char, index)
		if err != nil {
			return fmt.Errorf("filter failed: %v", err)
		}

		c.collections[newVarName] = filtered
		fmt.Printf("Filtered '%s' by '%c' at position %d → '%s' (%d words)\n",
			collectionName, char, index, newVarName, filtered.Count())
		return nil
	}
}

// Command: freq <wordlist> as <varname>
func (c *CLI) handleFreq(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 4 || parts[2] != "as" {
		return fmt.Errorf("invalid freq syntax. Use: freq <wordlist> as <varname>")
	}

	collectionName := parts[1]
	varname := parts[3]

	if !isValidVarName(varname) {
		return fmt.Errorf("invalid variable name: %s", varname)
	}

	collection, exists := c.collections[collectionName]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", collectionName)
	}

	freq := fixedlengthword.CharacterFrequencyFromCollection(collection)
	c.freqGrids[varname] = freq
	fmt.Printf("Created frequency grid from '%s' → '%s'\n", collectionName, varname)
	return nil
}

// Command: union <coll1> <coll2> as <varname>
func (c *CLI) handleUnion(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 5 || parts[3] != "as" {
		return fmt.Errorf("invalid union syntax. Use: union <coll1> <coll2> as <varname>")
	}

	coll1Name := parts[1]
	coll2Name := parts[2]
	varname := parts[4]

	if !isValidVarName(varname) {
		return fmt.Errorf("invalid variable name: %s", varname)
	}

	coll1, exists := c.collections[coll1Name]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", coll1Name)
	}

	coll2, exists := c.collections[coll2Name]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", coll2Name)
	}

	result, err := fixedlengthword.Union(coll1, coll2)
	if err != nil {
		return fmt.Errorf("union failed: %v", err)
	}

	c.collections[varname] = result
	fmt.Printf("Union of '%s' and '%s' → '%s' (%d words)\n",
		coll1Name, coll2Name, varname, result.Count())
	return nil
}

// Command: intersect <coll1> <coll2> as <varname>
func (c *CLI) handleIntersect(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 5 || parts[3] != "as" {
		return fmt.Errorf("invalid intersect syntax. Use: intersect <coll1> <coll2> as <varname>")
	}

	coll1Name := parts[1]
	coll2Name := parts[2]
	varname := parts[4]

	if !isValidVarName(varname) {
		return fmt.Errorf("invalid variable name: %s", varname)
	}

	coll1, exists := c.collections[coll1Name]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", coll1Name)
	}

	coll2, exists := c.collections[coll2Name]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", coll2Name)
	}

	result, err := fixedlengthword.Intersection(coll1, coll2)
	if err != nil {
		return fmt.Errorf("intersection failed: %v", err)
	}

	c.collections[varname] = result
	fmt.Printf("Intersection of '%s' and '%s' → '%s' (%d words)\n",
		coll1Name, coll2Name, varname, result.Count())
	return nil
}

// Command: diff <coll1> <coll2> as <varname>
func (c *CLI) handleDiff(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 5 || parts[3] != "as" {
		return fmt.Errorf("invalid diff syntax. Use: diff <coll1> <coll2> as <varname>")
	}

	coll1Name := parts[1]
	coll2Name := parts[2]
	varname := parts[4]

	if !isValidVarName(varname) {
		return fmt.Errorf("invalid variable name: %s", varname)
	}

	coll1, exists := c.collections[coll1Name]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", coll1Name)
	}

	coll2, exists := c.collections[coll2Name]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", coll2Name)
	}

	result, err := fixedlengthword.Difference(coll1, coll2)
	if err != nil {
		return fmt.Errorf("difference failed: %v", err)
	}

	c.collections[varname] = result
	fmt.Printf("Difference of '%s' - '%s' → '%s' (%d words)\n",
		coll1Name, coll2Name, varname, result.Count())
	return nil
}

// Command: add <word> to <collection> as <varname>
func (c *CLI) handleAdd(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 6 || parts[2] != "to" || parts[4] != "as" {
		return fmt.Errorf("invalid add syntax. Use: add <word> to <collection> as <varname>")
	}

	word := parts[1]
	collectionName := parts[3]
	varname := parts[5]

	if !isValidVarName(varname) {
		return fmt.Errorf("invalid variable name: %s", varname)
	}

	collection, exists := c.collections[collectionName]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", collectionName)
	}

	result, err := fixedlengthword.AddWord(collection, word)
	if err != nil {
		return fmt.Errorf("add word failed: %v", err)
	}

	c.collections[varname] = result
	fmt.Printf("Added '%s' to '%s' → '%s' (%d words)\n",
		word, collectionName, varname, result.Count())
	return nil
}

// Command: remove <word> from <collection> as <varname>
func (c *CLI) handleRemove(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 6 || parts[2] != "from" || parts[4] != "as" {
		return fmt.Errorf("invalid remove syntax. Use: remove <word> from <collection> as <varname>")
	}

	word := parts[1]
	collectionName := parts[3]
	varname := parts[5]

	if !isValidVarName(varname) {
		return fmt.Errorf("invalid variable name: %s", varname)
	}

	collection, exists := c.collections[collectionName]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", collectionName)
	}

	result, err := fixedlengthword.RemoveWord(collection, word)
	if err != nil {
		return fmt.Errorf("remove word failed: %v", err)
	}

	c.collections[varname] = result
	fmt.Printf("Removed '%s' from '%s' → '%s' (%d words)\n",
		word, collectionName, varname, result.Count())
	return nil
}

// Command: empty from <collection> as <varname>
func (c *CLI) handleEmpty(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 5 || parts[1] != "from" || parts[3] != "as" {
		return fmt.Errorf("invalid empty syntax. Use: empty from <collection> as <varname>")
	}

	collectionName := parts[2]
	varname := parts[4]

	if !isValidVarName(varname) {
		return fmt.Errorf("invalid variable name: %s", varname)
	}

	collection, exists := c.collections[collectionName]
	if !exists {
		return fmt.Errorf("collection '%s' does not exist", collectionName)
	}

	result, err := fixedlengthword.NewWordCollectionFromIndices(collection.Dictionary(), []int{})
	if err != nil {
		return fmt.Errorf("failed to create empty collection: %v", err)
	}

	c.collections[varname] = result
	fmt.Printf("Created empty collection from '%s' → '%s' (length %d)\n",
		collectionName, varname, result.Length())
	return nil
}

// Command: emptyfreq <length> as <varname>
func (c *CLI) handleEmptyFreq(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 4 || parts[2] != "as" {
		return fmt.Errorf("invalid emptyfreq syntax. Use: emptyfreq <length> as <varname>")
	}

	lengthStr := parts[1]
	varname := parts[3]

	if !isValidVarName(varname) {
		return fmt.Errorf("invalid variable name: %s", varname)
	}

	length, err := strconv.Atoi(lengthStr)
	if err != nil {
		return fmt.Errorf("invalid length: %s", lengthStr)
	}

	if length <= 0 {
		return fmt.Errorf("length must be positive")
	}

	freq := make(fixedlengthword.CharacterFrequency, length)
	for i := range freq {
		freq[i] = make([]int, fixedlengthword.AlphabetSize)
	}

	c.freqGrids[varname] = freq
	fmt.Printf("Created empty frequency grid of length %d → '%s'\n", length, varname)
	return nil
}

// Command: show <varname>
func (c *CLI) handleShow(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 2 {
		return fmt.Errorf("invalid show syntax. Use: show <varname>")
	}

	varname := parts[1]

	// Check if it's a word collection
	if collection, exists := c.collections[varname]; exists {
		c.showWordCollection(varname, collection)
		return nil
	}

	// Check if it's a frequency grid
	if freqgrid, exists := c.freqGrids[varname]; exists {
		c.showFrequencyGrid(varname, freqgrid)
		return nil
	}

	return fmt.Errorf("variable '%s' does not exist", varname)
}

func (c *CLI) showWordCollection(name string, collection *fixedlengthword.WordCollection) {
	count := collection.Count()
	if count == 0 {
		fmt.Printf("Word collection '%s' is empty\n", name)
		return
	}

	fmt.Printf("\nWord collection '%s': %d words (length %d)\n", name, count, collection.Length())

	displayCount := count
	if count > 100 {
		displayCount = 100
	}

	for i := 0; i < displayCount; i++ {
		word := collection.Get(i)
		if i > 0 && i%10 == 0 {
			fmt.Print("\n")
		}
		fmt.Printf("%-6s", word)
	}
	fmt.Println()

	if displayCount < count {
		fmt.Printf("... and %d more words\n", count-displayCount)
	}
}

func (c *CLI) showFrequencyGrid(name string, frequencies fixedlengthword.CharacterFrequency) {
	if len(frequencies) == 0 {
		fmt.Printf("Frequency grid '%s' is empty\n", name)
		return
	}

	wordLength := len(frequencies)

	columnWidths := make([]int, wordLength)
	for pos := 0; pos < wordLength; pos++ {
		maxFreq := 0
		for _, freq := range frequencies[pos] {
			if freq > maxFreq {
				maxFreq = freq
			}
		}
		columnWidths[pos] = len(strconv.Itoa(maxFreq))
		if columnWidths[pos] < 2 {
			columnWidths[pos] = 2
		}
	}

	fmt.Printf("\nFrequency grid '%s':\n", name)
	fmt.Print("   ")
	for pos := 0; pos < wordLength; pos++ {
		fmt.Printf("%*d", columnWidths[pos]+1, pos)
	}
	fmt.Println()

	for charIndex := 0; charIndex < 26; charIndex++ {
		char := rune('a' + charIndex)
		fmt.Printf("%c: ", char)

		for pos := 0; pos < wordLength; pos++ {
			freq := frequencies[pos][charIndex]
			fmt.Printf("%*d", columnWidths[pos]+1, freq)
		}
		fmt.Println()
	}
}

func isValidVarName(name string) bool {
	if len(name) == 0 {
		return false
	}
	for i, r := range name {
		if i == 0 {
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_') {
				return false
			}
		} else {
			if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_') {
				return false
			}
		}
	}
	return true
}

func (c *CLI) run() {
	fmt.Println("Interactive Word Filter CLI with Variables")
	fmt.Println("Type 'help' for available commands")
	c.printVars()

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("\n> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}

		command := strings.ToLower(parts[0])

		var err error
		switch command {
		case "help", "h":
			c.printHelp()

		case "exit", "quit", "q":
			fmt.Println("Goodbye!")
			return

		case "vars", "variables":
			c.printVars()

		case "load":
			err = c.handleLoad(input)

		case "filter":
			err = c.handleFilter(input)

		case "freq", "frequency":
			err = c.handleFreq(input)

		case "union":
			err = c.handleUnion(input)

		case "intersect", "intersection":
			err = c.handleIntersect(input)

		case "diff", "difference":
			err = c.handleDiff(input)

		case "add":
			err = c.handleAdd(input)

		case "remove", "rm":
			err = c.handleRemove(input)

		case "empty":
			err = c.handleEmpty(input)

		case "emptyfreq":
			err = c.handleEmptyFreq(input)

		case "show":
			err = c.handleShow(input)

		default:
			fmt.Printf("Unknown command: %s. Type 'help' for available commands.\n", command)
		}

		if err != nil {
			fmt.Printf("Error: %v\n", err)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading input: %v", err)
	}
}

func main() {
	cli := NewCLI()
	cli.run()
}