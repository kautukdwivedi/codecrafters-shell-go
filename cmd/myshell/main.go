package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// 1. Print the shell prompt
	fmt.Fprint(os.Stdout, "$ ")

	// 2. Read user input
	input, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		// Handle EOF (Ctrl+D) or other errors gracefully
		fmt.Fprintln(os.Stderr, "Error reading input:", err)
		os.Exit(1)
	}

	// 3. Trim the newline character (\n) from the end of the input
	// This is crucial because ReadString includes the enter key press.
	command := strings.TrimSpace(input)

	// 4. Handle invalid command
	// For this stage, we treat EVERYTHING as invalid.
	// We check if the command is not empty to avoid printing errors for just pressing Enter.
	if command != "" {
		fmt.Fprintf(os.Stdout, "%s: command not found\n", command)
	}
}