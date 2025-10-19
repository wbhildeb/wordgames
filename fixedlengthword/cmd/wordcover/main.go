package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"wordgames/fixedlengthword"
)

type WordCover struct {
	dict           *fixedlengthword.Dictionary
	solution       []string // Words in the solution
	candidates     *fixedlengthword.WordCollection
	constraintN    int  // N for "exactly N common positions"
	verbose        bool
	candidatesPage int  // For pagination
	pageSize       int
}

func main() {
	verbose := flag.Bool("verbose", false, "Show detailed progress")
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		fmt.Println("Usage: wordcover <wordfile> [seed_word]")
		fmt.Println("  wordfile: Path to word list file (one word per line)")
		fmt.Println("  seed_word: Optional starting word")
		fmt.Println("\nFlags:")
		fmt.Println("  --verbose: Show detailed progress and statistics")
		os.Exit(1)
	}

	wordfile := args[0]
	var seedWord string
	if len(args) > 1 {
		seedWord = args[1]
	}

	// Load dictionary
	dict, err := fixedlengthword.LoadFromFile(wordfile)
	if err != nil {
		log.Fatalf("Failed to load word list: %v", err)
	}

	wc := &WordCover{
		dict:        dict,
		solution:    []string{},
		constraintN: 0,
		verbose:     *verbose,
		pageSize:    20,
	}

	// Initialize candidates to all words
	wc.candidates = &fixedlengthword.WordCollection{}
	*wc.candidates = dict.WordCollection()

	fmt.Printf("Loaded %d words (length %d)\n", dict.Count(), dict.Length())

	// Add seed word if provided
	if seedWord != "" {
		if err := wc.addWord(seedWord); err != nil {
			log.Fatalf("Failed to add seed word '%s': %v", seedWord, err)
		}
		fmt.Printf("Started with seed word: %s\n", seedWord)
	}

	wc.printStatus()
	wc.run()
}

func (wc *WordCover) run() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("\nType 'help' for available commands")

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

		switch command {
		case "help", "h", "?":
			wc.printHelp()

		case "exit", "quit", "q":
			fmt.Println("Goodbye!")
			return

		case "candidates", "c":
			wc.showCandidates()

		case "add", "a":
			if len(parts) < 2 {
				fmt.Println("Usage: add <word> or add <number>")
				continue
			}
			wc.handleAdd(parts[1])

		case "show", "s":
			wc.showSolution()

		case "stats", "stat":
			wc.showStats()

		case "relax", "r":
			if len(parts) < 2 {
				fmt.Println("Usage: relax <n>")
				continue
			}
			wc.handleRelax(parts[1])

		case "export", "e":
			if len(parts) < 2 {
				fmt.Println("Usage: export <filename>")
				continue
			}
			wc.handleExport(parts[1])

		case "undo", "u":
			wc.handleUndo()

		case "next", "n":
			wc.candidatesPage++
			wc.showCandidates()

		case "prev", "p":
			if wc.candidatesPage > 0 {
				wc.candidatesPage--
			}
			wc.showCandidates()

		case "reset":
			wc.solution = []string{}
			wc.candidates = &fixedlengthword.WordCollection{}
			*wc.candidates = wc.dict.WordCollection()
			wc.constraintN = 0
			wc.candidatesPage = 0
			fmt.Println("Reset to empty solution")
			wc.printStatus()

		default:
			fmt.Printf("Unknown command: %s. Type 'help' for available commands.\n", command)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading input: %v", err)
	}
}

func (wc *WordCover) printHelp() {
	fmt.Println("\nAvailable commands:")
	fmt.Println("  candidates, c       - Show words with exactly", wc.constraintN, "common positions")
	fmt.Println("  add <word>, a       - Add specific word to solution")
	fmt.Println("  add <n>             - Add the nth word from candidates list")
	fmt.Println("  show, s             - Show current solution words")
	fmt.Println("  stats               - Show detailed statistics")
	fmt.Println("  relax <n>, r        - Change constraint to exactly N common positions")
	fmt.Println("  export <file>, e    - Export current solution to file")
	fmt.Println("  undo, u             - Remove last added word")
	fmt.Println("  next, n             - Show next page of candidates")
	fmt.Println("  prev, p             - Show previous page of candidates")
	fmt.Println("  reset               - Clear solution and start over")
	fmt.Println("  help, h, ?          - Show this help")
	fmt.Println("  exit, quit, q       - Exit program")
	fmt.Println("\nExamples:")
	fmt.Println("  candidates          - Show available words")
	fmt.Println("  add 1               - Add first candidate")
	fmt.Println("  add walks           - Add 'walks' to solution")
	fmt.Println("  relax 1             - Allow words with exactly 1 common position")
	fmt.Println("  export solution.txt - Save solution to file")
}

func (wc *WordCover) printStatus() {
	fmt.Printf("Solution: %d words", len(wc.solution))
	if len(wc.solution) > 0 {
		fmt.Printf(" (%s", wc.solution[0])
		for i := 1; i < len(wc.solution) && i < 5; i++ {
			fmt.Printf(", %s", wc.solution[i])
		}
		if len(wc.solution) > 5 {
			fmt.Printf(", ... +%d more", len(wc.solution)-5)
		}
		fmt.Print(")")
	}
	fmt.Println()
	fmt.Printf("Constraint: exactly %d common positions\n", wc.constraintN)
	fmt.Printf("Candidates: %d words\n", wc.candidates.Count())
}

func (wc *WordCover) addWord(word string) error {
	word = strings.ToLower(strings.TrimSpace(word))

	// Check if word exists in dictionary
	if !wc.dict.Contains(word) {
		return fmt.Errorf("word '%s' not found in dictionary", word)
	}

	// Check if already in solution
	for _, w := range wc.solution {
		if w == word {
			return fmt.Errorf("word '%s' already in solution", word)
		}
	}

	// Check if it meets constraint with current solution
	if len(wc.solution) > 0 {
		solutionColl, err := fixedlengthword.NewWordCollection(wc.dict, wc.solution)
		if err != nil {
			return fmt.Errorf("failed to create solution collection: %v", err)
		}

		solutionFreq := fixedlengthword.CharacterFrequencyFromCollection(solutionColl)

		// Count common positions for this word
		testColl, err := fixedlengthword.NewWordCollection(wc.dict, []string{word})
		if err != nil {
			return fmt.Errorf("failed to create test collection: %v", err)
		}

		// Filter to see if this word would match our constraint
		filtered, err := fixedlengthword.FilterWithExactlyNCommonPositions(testColl, solutionFreq, wc.constraintN)
		if err != nil {
			return fmt.Errorf("failed to check constraint: %v", err)
		}

		if filtered.Count() == 0 {
			return fmt.Errorf("word '%s' has %s %d common positions with solution (violates constraint)", word, "not exactly", wc.constraintN)
		}
	}

	// Add to solution
	wc.solution = append(wc.solution, word)

	// Update candidates
	if err := wc.updateCandidates(); err != nil {
		// Rollback
		wc.solution = wc.solution[:len(wc.solution)-1]
		return fmt.Errorf("failed to update candidates: %v", err)
	}

	wc.candidatesPage = 0

	if wc.verbose {
		fmt.Printf("Added '%s' to solution (position %d)\n", word, len(wc.solution))
	}

	return nil
}

func (wc *WordCover) updateCandidates() error {
	if len(wc.solution) == 0 {
		allWords := wc.dict.WordCollection()
		wc.candidates = &allWords
		return nil
	}

	solutionColl, err := fixedlengthword.NewWordCollection(wc.dict, wc.solution)
	if err != nil {
		return err
	}

	solutionFreq := fixedlengthword.CharacterFrequencyFromCollection(solutionColl)

	// Get all words from dictionary
	allWords := wc.dict.WordCollection()

	// Filter to words with exactly N common positions
	filtered, err := fixedlengthword.FilterWithExactlyNCommonPositions(&allWords, solutionFreq, wc.constraintN)
	if err != nil {
		return err
	}

	// Remove words already in solution
	var finalIndices []int
	for i := 0; i < filtered.Count(); i++ {
		word := filtered.Get(i)
		inSolution := false
		for _, solWord := range wc.solution {
			if word == solWord {
				inSolution = true
				break
			}
		}
		if !inSolution {
			dictIdx := wc.dict.IndexOf(word)
			if dictIdx != -1 {
				finalIndices = append(finalIndices, dictIdx)
			}
		}
	}

	finalColl, err := fixedlengthword.NewWordCollectionFromIndices(wc.dict, finalIndices)
	if err != nil {
		return err
	}

	wc.candidates = finalColl
	return nil
}

func (wc *WordCover) handleAdd(arg string) {
	// Try to parse as number first
	if num, err := strconv.Atoi(arg); err == nil {
		// It's a number - add nth candidate
		if num < 1 || num > wc.candidates.Count() {
			fmt.Printf("Invalid candidate number. Must be between 1 and %d\n", wc.candidates.Count())
			return
		}
		word := wc.candidates.Get(num - 1) // Convert to 0-indexed
		if err := wc.addWord(word); err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		fmt.Printf("Added '%s' (candidate #%d)\n", word, num)
	} else {
		// It's a word
		if err := wc.addWord(arg); err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		fmt.Printf("Added '%s'\n", arg)
	}

	wc.printStatus()

	// Auto-show candidates if any remain
	if wc.candidates.Count() > 0 && wc.candidates.Count() <= 50 {
		fmt.Println("\nRemaining candidates:")
		wc.showCandidates()
	}
}

func (wc *WordCover) showCandidates() {
	if wc.candidates.Count() == 0 {
		fmt.Println("No candidates available with current constraint.")
		fmt.Println("Try 'relax <n>' to allow words with exactly N common positions.")
		return
	}

	start := wc.candidatesPage * wc.pageSize
	if start >= wc.candidates.Count() {
		wc.candidatesPage = 0
		start = 0
	}

	end := start + wc.pageSize
	if end > wc.candidates.Count() {
		end = wc.candidates.Count()
	}

	fmt.Printf("\nCandidates (showing %d-%d of %d):\n", start+1, end, wc.candidates.Count())

	for i := start; i < end; i++ {
		word := wc.candidates.Get(i)
		fmt.Printf("  %3d. %s\n", i+1, word)
	}

	if end < wc.candidates.Count() {
		fmt.Printf("\nType 'next' or 'n' to see more candidates\n")
	}
	if start > 0 {
		fmt.Printf("Type 'prev' or 'p' to see previous candidates\n")
	}
}

func (wc *WordCover) showSolution() {
	if len(wc.solution) == 0 {
		fmt.Println("Solution is empty")
		return
	}

	fmt.Printf("\nCurrent solution (%d words):\n", len(wc.solution))
	for i, word := range wc.solution {
		fmt.Printf("  %2d. %s\n", i+1, word)
	}
}

func (wc *WordCover) showStats() {
	fmt.Println("\n=== Statistics ===")
	fmt.Printf("Solution words: %d\n", len(wc.solution))
	fmt.Printf("Constraint: exactly %d common positions\n", wc.constraintN)
	fmt.Printf("Candidates remaining: %d\n", wc.candidates.Count())
	fmt.Printf("Dictionary size: %d words\n", wc.dict.Count())
	fmt.Printf("Word length: %d\n", wc.dict.Length())

	if len(wc.solution) > 0 {
		// Calculate position coverage
		positions := make(map[string]bool)
		for _, word := range wc.solution {
			for pos, char := range word {
				key := fmt.Sprintf("%d:%c", pos, char)
				positions[key] = true
			}
		}
		fmt.Printf("Unique character-positions covered: %d/%d\n", len(positions), len(wc.solution)*wc.dict.Length())

		fmt.Println("\nSolution words:")
		for i, word := range wc.solution {
			fmt.Printf("  %2d. %s\n", i+1, word)
		}
	}
}

func (wc *WordCover) handleRelax(arg string) {
	n, err := strconv.Atoi(arg)
	if err != nil {
		fmt.Printf("Invalid number: %s\n", arg)
		return
	}

	if n < 0 || n > wc.dict.Length() {
		fmt.Printf("N must be between 0 and %d\n", wc.dict.Length())
		return
	}

	wc.constraintN = n
	fmt.Printf("Relaxed constraint to: exactly %d common positions\n", n)

	if err := wc.updateCandidates(); err != nil {
		fmt.Printf("Error updating candidates: %v\n", err)
		return
	}

	wc.candidatesPage = 0
	wc.printStatus()
}

func (wc *WordCover) handleExport(filename string) {
	if len(wc.solution) == 0 {
		fmt.Println("Solution is empty, nothing to export")
		return
	}

	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("Failed to create file: %v\n", err)
		return
	}
	defer file.Close()

	for _, word := range wc.solution {
		fmt.Fprintln(file, word)
	}

	fmt.Printf("Exported %d words to %s\n", len(wc.solution), filename)
}

func (wc *WordCover) handleUndo() {
	if len(wc.solution) == 0 {
		fmt.Println("Solution is empty, nothing to undo")
		return
	}

	removed := wc.solution[len(wc.solution)-1]
	wc.solution = wc.solution[:len(wc.solution)-1]

	if err := wc.updateCandidates(); err != nil {
		fmt.Printf("Error updating candidates: %v\n", err)
		// Try to restore
		wc.solution = append(wc.solution, removed)
		return
	}

	wc.candidatesPage = 0
	fmt.Printf("Removed '%s' from solution\n", removed)
	wc.printStatus()
}
