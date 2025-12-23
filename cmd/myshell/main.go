package main

import (
	"bufio"   // Buffered I/O: Used for reading input text efficiently
	"fmt"     // Formatted I/O: Used for printing to the console
	"os"      // Operating System: Used for accessing Stdin/Stdout and exiting the program
	"strings" // String manipulation: Used for splitting and trimming text
)

func main() {
	// Create a reader that listens to Standard Input (os.Stdin).
	// We initialize this ONCE outside the loop for better performance.
	reader := bufio.NewReader(os.Stdin)

	// Start the infinite loop. This is the "Loop" in REPL.
	// It ensures the shell keeps asking for input until we explicitly tell it to exit.
	for {
		// Print the shell prompt "$ " to Standard Output.
		// We use Fprint (not Println) because we want the cursor to stay on the same line.
		fmt.Fprint(os.Stdout, "$ ")

		// Read everything the user types until they press Enter ('\n').
		// This pauses the program here waiting for input.
		input, err := reader.ReadString('\n')
		if err != nil {
			// If there is an error (like the user pressing Ctrl+D for EOF),
			// we break the loop to exit the shell gracefully.
			break
		}

		// Remove whitespace (newlines and spaces) from the start and end of the input.
		// "echo hello\n" becomes "echo hello"
		input = strings.TrimSpace(input)

		// If the input is empty (the user just pressed Enter), skip the rest
		// and restart the loop to show the prompt again.
		if input == "" {
			continue
		}

		// Parse the input:
		// strings.Fields splits the string by whitespace.
		// It handles multiple spaces correctly (e.g., "echo   hello" -> ["echo", "hello"]).
		parts := strings.Fields(input)

		// The first word is the command (e.g., "echo", "exit", "ls")
		command := parts[0]

		// Everything after the first word are the arguments (e.g., ["hello", "world"])
		args := parts[1:]

		// Handle the specific command using a switch statement
		switch command {
		case "exit":
			// Terminate the program immediately with status code 0 (success).
			os.Exit(0)

		case "echo":
			// Join the argument slice back into a single string separated by spaces.
			// e.g., ["hello", "world"] becomes "hello world"
			output := strings.Join(args, " ")
			
			// Print the resulting string to the console with a newline at the end.
			fmt.Println(output)

		default:
			// If the command doesn't match any known cases, print an error.
			fmt.Fprintf(os.Stdout, "%s: command not found\n", command)
		}
	}
}