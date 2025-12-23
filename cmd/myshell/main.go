package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode" // <--- NEW IMPORT: To check for spaces/tabs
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

		// --- CHANGED: Use our custom parser instead of strings.Fields ---
		parts := parseInput(input)
		if len(parts) == 0 {
			continue
		}
		
		command := parts[0]
		args := parts[1:]

		switch command {
		case "exit":
			os.Exit(0)

		case "echo":
			output := strings.Join(args, " ")
			fmt.Println(output)
		
		case "pwd":
			dir, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error getting current directory:", err)
			} else {
				fmt.Println(dir)
			}

		case "cd":
			if len(args) > 0 {
				path := args[0]
				if path == "~" {
					path = os.Getenv("HOME")
				}
				err := os.Chdir(path)
				if err != nil {
					fmt.Fprintf(os.Stdout, "cd: %s: No such file or directory\n", path)
				}
			}

		case "type":
			if len(args) > 0 {
				cmdToCheck := args[0]
				switch cmdToCheck {
				case "echo", "exit", "type", "pwd", "cd":
					fmt.Printf("%s is a shell builtin\n", cmdToCheck)
				default:
					envPath := os.Getenv("PATH")
					paths := filepath.SplitList(envPath)
					found := false
					for _, dir := range paths {
						fullPath := filepath.Join(dir, cmdToCheck)
						fileInfo, err := os.Stat(fullPath)
						if err == nil {
							mode := fileInfo.Mode()
							if !mode.IsDir() && mode&0111 != 0 {
								fmt.Printf("%s is %s\n", cmdToCheck, fullPath)
								found = true
								break
							}
						}
					}
					if !found {
						fmt.Printf("%s: not found\n", cmdToCheck)
					}
				}
			}

		default:
			cmd := exec.Command(command, args...)
			cmd.Stderr = os.Stderr
			cmd.Stdout = os.Stdout
			err := cmd.Run()
			if err != nil {
				if _, ok := err.(*exec.ExitError); !ok {
					fmt.Printf("%s: command not found\n", command)
				}
			}
		}
	}
}

// parseInput splits the command line into arguments, respecting single quotes.
// Example: "echo 'hello world'" -> ["echo", "hello world"]
func parseInput(input string) []string {
	var args []string
	var currentArg strings.Builder
	inSingleQuotes := false
	
	// We use this to track if we are currently building an argument
	// This helps distinguish between "  " (multiple spaces) and "" (empty quoted string)
	inArg := false 

	for _, char := range input {
		if char == '\'' {
			// Toggle quote state
			inSingleQuotes = !inSingleQuotes
			// Seeing a quote means we are definitely starting/continuing an argument
			inArg = true 
			continue
		}

		// If it's a space AND we are NOT in quotes, it's a separator
		if unicode.IsSpace(char) && !inSingleQuotes {
			if inArg {
				args = append(args, currentArg.String())
				currentArg.Reset()
				inArg = false
			}
			continue
		}

		// Otherwise, it's a normal character
		currentArg.WriteRune(char)
		inArg = true
	}

	// If we have a leftover argument at the end, add it
	if inArg {
		args = append(args, currentArg.String())
	}

	return args
}