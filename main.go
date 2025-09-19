package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"wordgames/analyzer"
	"wordgames/fixedlengthword"
)

type CLI struct {
	originalList        fixedlengthword.List
	originalFrequencies analyzer.CharacterFrequency
	currentList         fixedlengthword.FilterableList
	analyzer            analyzer.WordAnalyzer
	filterCommands      []string
}

func NewCLI() *CLI {
	fmt.Println("Loading Wordle word list...")
	words, err := fixedlengthword.LoadFromFile("data/wordle_words.txt")
	if err != nil {
		log.Fatalf("Failed to load word list: %v", err)
	}

	fmt.Printf("Loaded %d words of length %d\n", words.Count(), words.Length())

	analyzer := analyzer.NewBasicAnalyzer()
	originalFreqs := analyzer.CharacterFrequencyByIndex(words)

	return &CLI{
		originalList:        words,
		originalFrequencies: originalFreqs,
		currentList:         fixedlengthword.NewFilterableList(words),
		analyzer:            analyzer,
		filterCommands:      []string{},
	}
}

func (c *CLI) printHelp() {
	fmt.Println("\nAvailable commands:")
	fmt.Println("  filter <char><pos>  - Filter by character at position (e.g., 'filter a0', 'filter s4')")
	fmt.Println("  filter <pos><char>  - Filter by position then character (e.g., 'filter 0a', 'filter 4s')")
	fmt.Println("  uncommon            - Filter to words with character-positions not found in original dataset")
	fmt.Println("  list [n]            - List current words, optionally limit to n words")
	fmt.Println("  freq                - Show character frequency grid for current list")
	fmt.Println("  reset               - Reset to original word list")
	fmt.Println("  status              - Show current filter status")
	fmt.Println("  help                - Show this help")
	fmt.Println("  exit                - Exit the program")
}

func (c *CLI) printStatus() {
	fmt.Printf("\nCurrent list: %d words (filtered from %d)\n",
		c.currentList.Count(), c.originalList.Count())

	if len(c.filterCommands) > 0 {
		fmt.Printf("Active filters: %s\n", strings.Join(c.filterCommands, " → "))
	} else {
		fmt.Println("No active filters")
	}
}

func (c *CLI) listWords(limit int) {
	count := c.currentList.Count()
	if count == 0 {
		fmt.Println("No words match the current filters")
		return
	}

	displayCount := count
	if limit > 0 && limit < count {
		displayCount = limit
	}

	fmt.Printf("\nShowing %d of %d words:\n", displayCount, count)

	for i := 0; i < displayCount; i++ {
		word := c.currentList.Get(i)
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

func (c *CLI) showFrequency() {
	frequencies := c.analyzer.CharacterFrequencyByIndex(c.currentList)

	if len(frequencies) == 0 {
		fmt.Println("No frequency data available")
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

	fmt.Printf("\nCharacter frequency grid (%d words):\n", c.currentList.Count())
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

func (c *CLI) parseFilter(input string) (rune, int, error) {
	parts := strings.Fields(input)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid filter format. Use: filter <char><pos> or filter <pos><char>")
	}

	filterArg := strings.ToLower(parts[1])

	charPosRegex := regexp.MustCompile(`^([a-z])([0-4])$`)
	posCharRegex := regexp.MustCompile(`^([0-4])([a-z])$`)

	if matches := charPosRegex.FindStringSubmatch(filterArg); matches != nil {
		char := rune(matches[1][0])
		pos, _ := strconv.Atoi(matches[2])
		return char, pos, nil
	}

	if matches := posCharRegex.FindStringSubmatch(filterArg); matches != nil {
		pos, _ := strconv.Atoi(matches[1])
		char := rune(matches[2][0])
		return char, pos, nil
	}

	return 0, 0, fmt.Errorf("invalid filter format. Use: filter <char><pos> (e.g., 'filter a0') or filter <pos><char> (e.g., 'filter 0a')")
}

func (c *CLI) applyFilter(char rune, pos int) {
	c.currentList = c.currentList.FilterByCharacterAtIndex(char, pos)
	filterDesc := fmt.Sprintf("%c@%d", char, pos)
	c.filterCommands = append(c.filterCommands, filterDesc)

	fmt.Printf("Applied filter: %c at position %d\n", char, pos)
	fmt.Printf("Remaining words: %d\n", c.currentList.Count())
}

func (c *CLI) reset() {
	c.currentList = fixedlengthword.NewFilterableList(c.originalList)
	c.filterCommands = []string{}
	fmt.Println("Reset to original word list")
	fmt.Printf("Word count: %d\n", c.currentList.Count())
}

func (c *CLI) applyUncommonFilter() {
	filtered := c.analyzer.FilterByZeroFrequency(c.currentList, c.originalFrequencies)

	c.currentList = fixedlengthword.NewFilterableList(filtered)
	c.filterCommands = append(c.filterCommands, "uncommon")

	fmt.Printf("Applied uncommon filter: words with character-positions not in original dataset\n")
	fmt.Printf("Remaining words: %d\n", c.currentList.Count())
}

func (c *CLI) run() {
	fmt.Println("Interactive Word Filter CLI")
	fmt.Println("Type 'help' for available commands")
	c.printStatus()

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
		command := strings.ToLower(parts[0])

		switch command {
		case "help", "h":
			c.printHelp()

		case "exit", "quit", "q":
			fmt.Println("Goodbye!")
			return

		case "status":
			c.printStatus()

		case "reset":
			c.reset()

		case "list", "l":
			limit := 0
			if len(parts) > 1 {
				if n, err := strconv.Atoi(parts[1]); err == nil && n > 0 {
					limit = n
				}
			}
			c.listWords(limit)

		case "freq", "frequency":
			c.showFrequency()

		case "filter", "f":
			if char, pos, err := c.parseFilter(input); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				c.applyFilter(char, pos)
			}

		case "uncommon", "zero":
			c.applyUncommonFilter()

		default:
			fmt.Printf("Unknown command: %s. Type 'help' for available commands.\n", command)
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