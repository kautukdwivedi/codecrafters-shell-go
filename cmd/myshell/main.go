package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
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

// parseInput splits the command line into arguments, handling all quoting rules.
func parseInput(input string) []string {
	var args []string
	var currentArg strings.Builder
	
	inSingleQuotes := false
	inDoubleQuotes := false
	inArg := false // Tracks if we are currently building an argument

	// We use an index loop so we can "peek" ahead at i+1
	for i := 0; i < len(input); i++ {
		char := input[i]

		// 1. Handle Single Quotes (Simplest: everything is literal)
		if inSingleQuotes {
			if char == '\'' {
				inSingleQuotes = false
			} else {
				currentArg.WriteByte(char)
				inArg = true
			}
			continue
		}

		// 2. Handle Double Quotes
		if inDoubleQuotes {
			if char == '"' {
				inDoubleQuotes = false
			} else if char == '\\' {
				// Peek at the next character
				if i+1 < len(input) {
					nextChar := input[i+1]
					// Inside double quotes, backslash ONLY escapes \ and " and $ and newline.
					if nextChar == '\\' || nextChar == '"' || nextChar == '$' || nextChar == '\n' {
						currentArg.WriteByte(nextChar)
						i++ // Skip the next character since we just consumed it
					} else {
						// For other characters (like \a), the backslash is preserved literally
						currentArg.WriteByte('\\')
						// We do NOT skip; the next loop iteration will handle 'a'
					}
					inArg = true
				} else {
					// Trailing backslash at end of string
					currentArg.WriteByte('\\')
					inArg = true
				}
			} else {
				currentArg.WriteByte(char)
				inArg = true
			}
			continue
		}

		// 3. Handle Backslash Outside Quotes
		if char == '\\' {
			if i+1 < len(input) {
				currentArg.WriteByte(input[i+1])
				i++ // Skip next char
				inArg = true
			}
			continue
		}

		// 4. Handle Start of Quotes
		if char == '\'' {
			inSingleQuotes = true
			inArg = true // Ensure empty quotes '' are counted as an empty argument
			continue
		}
		if char == '"' {
			inDoubleQuotes = true
			inArg = true // Ensure empty quotes "" are counted as an empty argument
			continue
		}

		// 5. Handle Spaces
		if unicode.IsSpace(rune(char)) {
			if inArg {
				args = append(args, currentArg.String())
				currentArg.Reset()
				inArg = false
			}
			continue
		}

		// 6. Normal Characters
		currentArg.WriteByte(char)
		inArg = true
	}

	// Append the final argument if exists
	if inArg {
		args = append(args, currentArg.String())
	}

	return args
}