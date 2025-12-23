package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"       // <--- NEW IMPORT: To execute external commands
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
			// (Keep previous 'type' logic exactly as is)
			if len(args) > 0 {
				cmdToCheck := args[0]
				switch cmdToCheck {
				case "echo", "exit", "type":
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

		// --- NEW: Handle External Programs ---
		default:
			// 1. Prepare the command
			cmd := exec.Command(command, args...)

			// 2. Connect the output of the command to the output of our shell
			// If we don't do this, the command runs silently in the background!
			cmd.Stderr = os.Stderr
			cmd.Stdout = os.Stdout

			// 3. Run the command
			err := cmd.Run()
			if err != nil {
				// 4. Handle errors
				// exec.ExitError means the command ran but returned a non-zero exit code (like grep finding nothing).
				// In that case, we DO NOT print "command not found".
				// We only print "command not found" if it wasn't an ExitError (meaning it likely wasn't found).
				if _, ok := err.(*exec.ExitError); !ok {
					fmt.Printf("%s: command not found\n", command)
				}
			}
		}
	}
}