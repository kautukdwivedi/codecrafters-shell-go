package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Fprint(os.Stdout, "$ ")

		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}

		command := strings.TrimSpace(input)

		// --- Handle Builtin: exit ---
		// If the command is "exit" (or "exit 0"), we terminate the shell.
		// os.Exit(0) terminates the program with success status code 0.
		if command == "exit" || command == "exit 0" {
			os.Exit(0)
		}
		
		if command == "" {
			continue
		}

		fmt.Fprintf(os.Stdout, "%s: command not found\n", command)
	}
}