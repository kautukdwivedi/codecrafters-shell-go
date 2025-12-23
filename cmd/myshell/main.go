package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// 1. Create the reader once outside the loop for efficiency
	reader := bufio.NewReader(os.Stdin)

	// 2. Start the infinite loop
	for {
		// Print the prompt
		fmt.Fprint(os.Stdout, "$ ")

		// Read input
		input, err := reader.ReadString('\n')
		if err != nil {
			// If input stream closes (like Ctrl+D), exit the shell gracefully
			break
		}

		// Trim whitespace
		command := strings.TrimSpace(input)

		// Check if command is empty (user just pressed Enter)
		if command == "" {
			continue
		}

		// For now, treat everything as invalid
		fmt.Fprintf(os.Stdout, "%s: command not found\n", command)
	}
}