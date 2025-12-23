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

// parseInput splits the command line into arguments, respecting single AND double quotes.
func parseInput(input string) []string {
	var args []string
	var currentArg strings.Builder
	
	inSingleQuotes := false
	inDoubleQuotes := false // <--- NEW STATE
	
	inArg := false 

	for _, char := range input {
		// 1. Handle Single Quotes
		if char == '\'' {
			if inDoubleQuotes {
				// If we are inside double quotes, the single quote is just a literal character
				currentArg.WriteRune(char)
				inArg = true
			} else {
				// Otherwise, toggle single quote mode
				inSingleQuotes = !inSingleQuotes
				inArg = true 
			}
			continue
		}

		// 2. Handle Double Quotes
		if char == '"' {
			if inSingleQuotes {
				// If we are inside single quotes, the double quote is just a literal character
				currentArg.WriteRune(char)
				inArg = true
			} else {
				// Otherwise, toggle double quote mode
				inDoubleQuotes = !inDoubleQuotes
				inArg = true 
			}
			continue
		}

		// 3. Handle Spaces
		// It's only a separator if we are NOT in single quotes AND NOT in double quotes
		if unicode.IsSpace(char) && !inSingleQuotes && !inDoubleQuotes {
			if inArg {
				args = append(args, currentArg.String())
				currentArg.Reset()
				inArg = false
			}
			continue
		}

		// 4. Handle Normal Characters
		currentArg.WriteRune(char)
		inArg = true
	}

	if inArg {
		args = append(args, currentArg.String())
	}

	return args
}