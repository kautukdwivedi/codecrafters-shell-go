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

		// --- NEW: Handle Redirection (>, 1>) ---
		// By default, we write to Standard Output
		output := os.Stdout
		var outputFile *os.File = nil // Keep track so we can close it later

		// Scan tokens for redirection operators
		for i, part := range parts {
			if part == ">" || part == "1>" {
				// Ensure there is a filename after the operator
				if i+1 < len(parts) {
					filename := parts[i+1]

					// Open the file: Create if missing, Truncate (overwrite) if exists, Write Only
					f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
					if err != nil {
						fmt.Fprintln(os.Stderr, "Error opening file:", err)
						// If we can't open the file, we should probably stop processing this command
						// But for simplicity in this loop structure, we'll just let it fail or print to stdout
					} else {
						output = f
						outputFile = f
					}

					// Remove the operator and filename from the arguments list
					// e.g. ["echo", "hello", ">", "file"] becomes ["echo", "hello"]
					parts = append(parts[:i], parts[i+2:]...)
				}
				break // We assume only one redirection per command for now
			}
		}

		// Recalculate command and args after removing redirection tokens
		command := parts[0]
		args := parts[1:]

		switch command {
		case "exit":
			os.Exit(0)

		case "echo":
			// Update to write to 'output'
			outStr := strings.Join(args, " ")
			fmt.Fprintln(output, outStr)

		case "pwd":
			dir, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error getting current directory:", err)
			} else {
				// Update to write to 'output'
				fmt.Fprintln(output, dir)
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
			// Update to write to 'output'
			if len(args) > 0 {
				cmdToCheck := args[0]
				switch cmdToCheck {
				case "echo", "exit", "type", "pwd", "cd":
					fmt.Fprintf(output, "%s is a shell builtin\n", cmdToCheck)
				default:
					envPath := os.Getenv("PATH")
					pathList := filepath.SplitList(envPath)
					found := false
					for _, dir := range pathList {
						fullPath := filepath.Join(dir, cmdToCheck)
						fileInfo, err := os.Stat(fullPath)
						if err == nil {
							mode := fileInfo.Mode()
							if !mode.IsDir() && mode&0111 != 0 {
								fmt.Fprintf(output, "%s is %s\n", cmdToCheck, fullPath)
								found = true
								break
							}
						}
					}
					if !found {
						fmt.Fprintf(output, "%s: not found\n", cmdToCheck)
					}
				}
			}

		default:
			cmd := exec.Command(command, args...)
			// Connect Stderr to terminal (as per requirement: Error Output Is Not Redirected)
			cmd.Stderr = os.Stderr 
			// Connect Stdout to our 'output' (either terminal or file)
			cmd.Stdout = output 
			
			err := cmd.Run()
			if err != nil {
				if _, ok := err.(*exec.ExitError); !ok {
					fmt.Printf("%s: command not found\n", command)
				}
			}
		}

		// Close the file if we opened one
		if outputFile != nil {
			outputFile.Close()
		}
	}
}

// (Keeping parseInput exactly as it was in the previous step)
func parseInput(input string) []string {
	var args []string
	var currentArg strings.Builder
	
	inSingleQuotes := false
	inDoubleQuotes := false
	inArg := false 

	for i := 0; i < len(input); i++ {
		char := input[i]

		if inSingleQuotes {
			if char == '\'' {
				inSingleQuotes = false
			} else {
				currentArg.WriteByte(char)
				inArg = true
			}
			continue
		}

		if inDoubleQuotes {
			if char == '"' {
				inDoubleQuotes = false
			} else if char == '\\' {
				if i+1 < len(input) {
					nextChar := input[i+1]
					if nextChar == '\\' || nextChar == '"' || nextChar == '$' || nextChar == '\n' {
						currentArg.WriteByte(nextChar)
						i++ 
					} else {
						currentArg.WriteByte('\\')
					}
					inArg = true
				} else {
					currentArg.WriteByte('\\')
					inArg = true
				}
			} else {
				currentArg.WriteByte(char)
				inArg = true
			}
			continue
		}

		if char == '\\' {
			if i+1 < len(input) {
				currentArg.WriteByte(input[i+1])
				i++ 
				inArg = true
			}
			continue
		}

		if char == '\'' {
			inSingleQuotes = true
			inArg = true
			continue
		}
		if char == '"' {
			inDoubleQuotes = true
			inArg = true
			continue
		}

		if unicode.IsSpace(rune(char)) {
			if inArg {
				args = append(args, currentArg.String())
				currentArg.Reset()
				inArg = false
			}
			continue
		}

		currentArg.WriteByte(char)
		inArg = true
	}

	if inArg {
		args = append(args, currentArg.String())
	}

	return args
}