package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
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
			if len(args) > 0 {
				cmdToCheck := args[0]

				// 1. Check Builtins first
				switch cmdToCheck {
				case "echo", "exit", "type":
					fmt.Printf("%s is a shell builtin\n", cmdToCheck)
				
				// 2. If not builtin, Check PATH
				default:
					// Get the PATH environment variable (e.g., "/usr/bin:/usr/local/bin")
					envPath := os.Getenv("PATH")
					
					// Split the path into a list of directories.
					// SplitList automatically handles ":" (Linux/Mac) vs ";" (Windows)
					paths := filepath.SplitList(envPath)
					
					found := false
					
					// Iterate through every directory in PATH
					for _, dir := range paths {
						// Construct the full path (e.g., "/usr/bin/ls")
						fullPath := filepath.Join(dir, cmdToCheck)
						
						// Check if the file exists using os.Stat
						fileInfo, err := os.Stat(fullPath)
						
						if err == nil {
							// Check if it's not a directory AND has execute permissions
							// 0111 in octal checks if the executable bit is set for User, Group, or Other.
							mode := fileInfo.Mode()
							if !mode.IsDir() && mode&0111 != 0 {
								fmt.Printf("%s is %s\n", cmdToCheck, fullPath)
								found = true
								break // Stop searching once we find the first match
							}
						}
					}
					
					// If we checked all directories and didn't find it:
					if !found {
						fmt.Printf("%s: not found\n", cmdToCheck)
					}
				}
			}

		default:
			fmt.Fprintf(os.Stdout, "%s: command not found\n", command)
		}
	}
}