package completer

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type ShellCompleter struct {
	lastLine string
	tabCount int
}

func New() *ShellCompleter {
	return &ShellCompleter{}
}

// Do is called by the readline library when Tab is pressed.
func (c *ShellCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	currentLine := string(line)
	if currentLine == c.lastLine {
		c.tabCount++
	} else {
		c.lastLine = currentLine
		c.tabCount = 1
	}

	// 1. Identify Prefix
	start := pos
	for start > 0 && line[start-1] != ' ' {
		start--
	}
	prefix := string(line[start:pos])

	var matches []string

	// 2. Search Builtins
	builtins := []string{"echo", "exit", "type", "pwd", "cd", "history"}
	for _, b := range builtins {
		if strings.HasPrefix(b, prefix) {
			matches = append(matches, b)
		}
	}

	// 3. Search PATH
	if envPath := os.Getenv("PATH"); envPath != "" {
		seen := make(map[string]bool)
		for _, m := range matches {
			seen[m] = true
		}
		for _, dir := range filepath.SplitList(envPath) {
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, entry := range entries {
				name := entry.Name()
				if strings.HasPrefix(name, prefix) && !seen[name] {
					info, err := entry.Info()
					if err == nil && info.Mode()&0111 != 0 {
						matches = append(matches, name)
						seen[name] = true
					}
				}
			}
		}
	}
	sort.Strings(matches)

	// 4. Handle No Matches
	if len(matches) == 0 {
		fmt.Print("\007") // Bell
		return nil, 0
	}

	// 5. Calculate Longest Common Prefix (LCP)
	lcp := matches[0]
	for _, m := range matches {
		for !strings.HasPrefix(m, lcp) {
			lcp = lcp[:len(lcp)-1]
		}
	}

	// 6. Handle Completion Logic
	
	// Exact match (Single) -> Append space
	if len(matches) == 1 && matches[0] == lcp {
		if len(lcp) >= len(prefix) {
			suffix := lcp[len(prefix):] + " "
			c.lastLine = currentLine + suffix
			c.tabCount = 0
			return [][]rune{[]rune(suffix)}, 0
		}
	}

	// Partial match (extends current prefix)
	if len(lcp) > len(prefix) {
		suffix := lcp[len(prefix):]
		c.lastLine = currentLine + suffix
		c.tabCount = 0
		return [][]rune{[]rune(suffix)}, 0
	}

	// Ambiguous match
	if c.tabCount == 1 {
		fmt.Print("\007") // First tab: Bell
		return nil, 0
	}

	// Second tab: List options
	fmt.Printf("\n%s\n$ %s", strings.Join(matches, "  "), currentLine)
	c.tabCount = 0
	return nil, 0
}