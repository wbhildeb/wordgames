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
	wordLists  map[string]fixedlengthword.List
	freqGrids  map[string]fixedlengthword.CharacterFrequency
}

func NewCLI() *CLI {
	fmt.Println("Loading default Wordle word list...")
	words, err := fixedlengthword.LoadFromFile("data/wordle_words.txt")
	if err != nil {
		log.Fatalf("Failed to load word list: %v", err)
	}

	fmt.Printf("Loaded %d words of length %d as 'wordle'\n", words.Count(), words.Length())

	return &CLI{
		wordLists: map[string]fixedlengthword.List{
			"wordle": words,
		},
		freqGrids: make(map[string]fixedlengthword.CharacterFrequency),
	}
}

func (c *CLI) printHelp() {
	fmt.Println("\nAvailable commands:")
	fmt.Println("  load <filepath> into <varname>                      - Load word list from file")
	fmt.Println("  filter <wordlist> by <char> at <index> as <varname> - Filter by character at position")
	fmt.Println("  filter <wordlist> by uncommon <freqgrid> as <varname> - Filter by uncommon character positions")
	fmt.Println("  freq <wordlist> as <varname>                        - Create frequency grid")
	fmt.Println("  show <varname>                                      - Display word list or frequency grid")
	fmt.Println("  vars                                                - List all variables")
	fmt.Println("  help                                                - Show this help")
	fmt.Println("  exit                                                - Exit the program")
	fmt.Println("\nExamples:")
	fmt.Println("  load words.txt into mywords")
	fmt.Println("  filter wordle by h at 0 as hwords")
	fmt.Println("  freq wordle as wordlefreq")
	fmt.Println("  filter mywords by uncommon wordlefreq as uncommon")
	fmt.Println("  show hwords")
}

func (c *CLI) printVars() {
	fmt.Println("\nWord Lists:")
	for name, list := range c.wordLists {
		fmt.Printf("  %s: %d words (length %d)\n", name, list.Count(), list.Length())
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

	list, err := fixedlengthword.LoadFromFile(filepath)
	if err != nil {
		return fmt.Errorf("failed to load file: %v", err)
	}

	c.wordLists[varname] = list
	fmt.Printf("Loaded %d words of length %d into variable '%s'\n", list.Count(), list.Length(), varname)
	return nil
}

// Command: filter <wordlist> by <char> at <index> as <varname>
// Command: filter <wordlist> by uncommon <freqgrid> as <varname>
func (c *CLI) handleFilter(input string) error {
	parts := strings.Fields(input)
	if len(parts) < 6 {
		return fmt.Errorf("invalid filter syntax")
	}

	wordlistName := parts[1]
	if parts[2] != "by" {
		return fmt.Errorf("invalid filter syntax. Expected 'by' after wordlist name")
	}

	wordlist, exists := c.wordLists[wordlistName]
	if !exists {
		return fmt.Errorf("word list '%s' does not exist", wordlistName)
	}

	if parts[3] == "uncommon" {
		// filter <wordlist> by uncommon <freqgrid> as <varname>
		if len(parts) != 7 || parts[5] != "as" {
			return fmt.Errorf("invalid uncommon filter syntax. Use: filter <wordlist> by uncommon <freqgrid> as <varname>")
		}

		freqgridName := parts[4]
		newVarName := parts[6]

		if !isValidVarName(newVarName) {
			return fmt.Errorf("invalid variable name: %s", newVarName)
		}

		freqgrid, exists := c.freqGrids[freqgridName]
		if !exists {
			return fmt.Errorf("frequency grid '%s' does not exist", freqgridName)
		}

		filtered := fixedlengthword.FilterByZeroFrequency(wordlist, freqgrid)
		c.wordLists[newVarName] = filtered
		fmt.Printf("Filtered '%s' by uncommon positions from '%s' → '%s' (%d words)\n",
			wordlistName, freqgridName, newVarName, filtered.Count())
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

		filtered := fixedlengthword.FilterByCharacterPosition(wordlist, char, index)
		c.wordLists[newVarName] = filtered
		fmt.Printf("Filtered '%s' by '%c' at position %d → '%s' (%d words)\n",
			wordlistName, char, index, newVarName, filtered.Count())
		return nil
	}
}

// Command: freq <wordlist> as <varname>
func (c *CLI) handleFreq(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 4 || parts[2] != "as" {
		return fmt.Errorf("invalid freq syntax. Use: freq <wordlist> as <varname>")
	}

	wordlistName := parts[1]
	varname := parts[3]

	if !isValidVarName(varname) {
		return fmt.Errorf("invalid variable name: %s", varname)
	}

	wordlist, exists := c.wordLists[wordlistName]
	if !exists {
		return fmt.Errorf("word list '%s' does not exist", wordlistName)
	}

	freq := fixedlengthword.CharacterFrequencyByIndex(wordlist)
	c.freqGrids[varname] = freq
	fmt.Printf("Created frequency grid from '%s' → '%s'\n", wordlistName, varname)
	return nil
}

// Command: show <varname>
func (c *CLI) handleShow(input string) error {
	parts := strings.Fields(input)
	if len(parts) != 2 {
		return fmt.Errorf("invalid show syntax. Use: show <varname>")
	}

	varname := parts[1]

	// Check if it's a word list
	if wordlist, exists := c.wordLists[varname]; exists {
		c.showWordList(varname, wordlist)
		return nil
	}

	// Check if it's a frequency grid
	if freqgrid, exists := c.freqGrids[varname]; exists {
		c.showFrequencyGrid(varname, freqgrid)
		return nil
	}

	return fmt.Errorf("variable '%s' does not exist", varname)
}

func (c *CLI) showWordList(name string, list fixedlengthword.List) {
	count := list.Count()
	if count == 0 {
		fmt.Printf("Word list '%s' is empty\n", name)
		return
	}

	fmt.Printf("\nWord list '%s': %d words (length %d)\n", name, count, list.Length())

	displayCount := count
	if count > 100 {
		displayCount = 100
	}

	for i := 0; i < displayCount; i++ {
		word := list.Get(i)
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