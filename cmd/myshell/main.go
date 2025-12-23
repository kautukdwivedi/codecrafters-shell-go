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

func parseInput(input string) []string {
	var args []string
	var currentArg strings.Builder
	
	inSingleQuotes := false
	inDoubleQuotes := false
	escapeNext := false 
	
	inArg := false 

	for _, char := range input {
		if escapeNext {
			currentArg.WriteRune(char)
			escapeNext = false
			inArg = true
			continue
		}

		// LOGIC UPDATE:
		// We only trigger escaping if we are NOT in single quotes.
		// If we are in single quotes, this block is skipped, and '\' is written literally.
		if char == '\\' && !inSingleQuotes && !inDoubleQuotes {
			escapeNext = true
			inArg = true 
			continue
		}

		if char == '\'' {
			if inDoubleQuotes {
				currentArg.WriteRune(char)
				inArg = true
			} else {
				inSingleQuotes = !inSingleQuotes
				inArg = true 
			}
			continue
		}

		if char == '"' {
			if inSingleQuotes {
				currentArg.WriteRune(char)
				inArg = true
			} else {
				inDoubleQuotes = !inDoubleQuotes
				inArg = true 
			}
			continue
		}

		if unicode.IsSpace(char) && !inSingleQuotes && !inDoubleQuotes {
			if inArg {
				args = append(args, currentArg.String())
				currentArg.Reset()
				inArg = false
			}
			continue
		}

		currentArg.WriteRune(char)
		inArg = true
	}

	if inArg {
		args = append(args, currentArg.String())
	}

	return args
}