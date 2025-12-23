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

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}

		parts := strings.Fields(input)
		command := parts[0]
		args := parts[1:]

		switch command {
		case "exit":
			os.Exit(0)

		case "echo":
			output := strings.Join(args, " ")
			fmt.Println(output)

		case "type":
			// 1. Check if the user provided an argument (e.g., "type echo")
			if len(args) > 0 {
				cmdToCheck := args[0]

				// 2. Check against our list of known builtins
				switch cmdToCheck {
				case "echo", "exit", "type":
					// It is a builtin
					fmt.Printf("%s is a shell builtin\n", cmdToCheck)
				default:
					// For this stage, if it's not a builtin, we say not found.
					// (We will handle real files in the next stage)
					fmt.Printf("%s: not found\n", cmdToCheck)
				}
			}

		default:
			fmt.Fprintf(os.Stdout, "%s: command not found\n", command)
		}
	}
}