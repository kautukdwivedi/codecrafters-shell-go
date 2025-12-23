package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/chzyer/readline" // <--- NEW LIBRARY
)

// completer handles the Tab completion logic
var completer = readline.NewPrefixCompleter(
	readline.PcItem("echo"),
	readline.PcItem("exit"),
	// We only need echo and exit for this specific stage,
	// but normally you'd add "type", "pwd", "cd" here too.
)

func main() {
	// 1. Initialize the Readline instance
	l, err := readline.NewEx(&readline.Config{
		Prompt:          "$ ",
		AutoComplete:    completer, // Hook up our completer
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
		
		// These settings ensure it behaves like a normal shell
		HistorySearchFold: true,
	})
	if err != nil {
		panic(err)
	}
	defer l.Close()

	for {
		// 2. ReadLine returns the line string WITHOUT the newline character
		line, err := l.Readline()
		
		if err == readline.ErrInterrupt {
			// Handle Ctrl+C
			if len(line) == 0 {
				break
			} else {
				continue
			}
		} else if err == io.EOF {
			// Handle Ctrl+D
			break
		}

		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}

		// --- The rest of the logic is IDENTICAL to before ---
		parts := parseInput(input)
		if len(parts) == 0 {
			continue
		}

		stdoutDest := os.Stdout
		stderrDest := os.Stderr
		var openFiles []*os.File

		var finalArgs []string
		skipNext := false

		for i, part := range parts {
			if skipNext {
				skipNext = false
				continue
			}

			if part == ">" || part == "1>" {
				if i+1 < len(parts) {
					filename := parts[i+1]
					f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
					if err != nil {
						fmt.Fprintln(os.Stderr, "Error opening file:", err)
					} else {
						stdoutDest = f
						openFiles = append(openFiles, f)
					}
					skipNext = true
				}
			} else if part == ">>" || part == "1>>" {
				if i+1 < len(parts) {
					filename := parts[i+1]
					f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
					if err != nil {
						fmt.Fprintln(os.Stderr, "Error opening file:", err)
					} else {
						stdoutDest = f
						openFiles = append(openFiles, f)
					}
					skipNext = true
				}
			} else if part == "2>" {
				if i+1 < len(parts) {
					filename := parts[i+1]
					f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
					if err != nil {
						fmt.Fprintln(os.Stderr, "Error opening file:", err)
					} else {
						stderrDest = f
						openFiles = append(openFiles, f)
					}
					skipNext = true
				}
			} else if part == "2>>" {
				if i+1 < len(parts) {
					filename := parts[i+1]
					f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
					if err != nil {
						fmt.Fprintln(os.Stderr, "Error opening file:", err)
					} else {
						stderrDest = f
						openFiles = append(openFiles, f)
					}
					skipNext = true
				}
			} else {
				finalArgs = append(finalArgs, part)
			}
		}

		if len(finalArgs) == 0 {
			continue
		}

		command := finalArgs[0]
		args := finalArgs[1:]

		switch command {
		case "exit":
			os.Exit(0)

		case "echo":
			outStr := strings.Join(args, " ")
			fmt.Fprintln(stdoutDest, outStr)
		
		case "pwd":
			dir, err := os.Getwd()
			if err != nil {
				fmt.Fprintln(stderrDest, "Error getting current directory:", err)
			} else {
				fmt.Fprintln(stdoutDest, dir)
			}

		case "cd":
			if len(args) > 0 {
				path := args[0]
				if path == "~" {
					path = os.Getenv("HOME")
				}
				err := os.Chdir(path)
				if err != nil {
					fmt.Fprintf(stdoutDest, "cd: %s: No such file or directory\n", path)
				}
			}

		case "type":
			if len(args) > 0 {
				cmdToCheck := args[0]
				switch cmdToCheck {
				case "echo", "exit", "type", "pwd", "cd":
					fmt.Fprintf(stdoutDest, "%s is a shell builtin\n", cmdToCheck)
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
								fmt.Fprintf(stdoutDest, "%s is %s\n", cmdToCheck, fullPath)
								found = true
								break
							}
						}
					}
					if !found {
						fmt.Fprintf(stdoutDest, "%s: not found\n", cmdToCheck)
					}
				}
			}

		default:
			cmd := exec.Command(command, args...)
			cmd.Stdout = stdoutDest
			cmd.Stderr = stderrDest 
			err := cmd.Run()
			if err != nil {
				if _, ok := err.(*exec.ExitError); !ok {
					fmt.Printf("%s: command not found\n", command)
				}
			}
		}

		for _, f := range openFiles {
			f.Close()
		}
	}
}

// (parseInput remains exactly the same as before - omitted for brevity unless you need it pasted again)
func parseInput(input string) []string {
	var args []string
	var currentArg strings.Builder
	inSingleQuotes := false
	inDoubleQuotes := false
	inArg := false 
	for i := 0; i < len(input); i++ {
		char := input[i]
		if inSingleQuotes {
			if char == '\'' { inSingleQuotes = false } else { currentArg.WriteByte(char); inArg = true }
			continue
		}
		if inDoubleQuotes {
			if char == '"' { inDoubleQuotes = false } else if char == '\\' {
				if i+1 < len(input) {
					nextChar := input[i+1]
					if nextChar == '\\' || nextChar == '"' || nextChar == '$' || nextChar == '\n' { currentArg.WriteByte(nextChar); i++ } else { currentArg.WriteByte('\\') }
					inArg = true
				} else { currentArg.WriteByte('\\'); inArg = true }
			} else { currentArg.WriteByte(char); inArg = true }
			continue
		}
		if char == '\\' {
			if i+1 < len(input) { currentArg.WriteByte(input[i+1]); i++; inArg = true }
			continue
		}
		if char == '\'' { inSingleQuotes = true; inArg = true; continue }
		if char == '"' { inDoubleQuotes = true; inArg = true; continue }
		if unicode.IsSpace(rune(char)) {
			if inArg { args = append(args, currentArg.String()); currentArg.Reset(); inArg = false }
			continue
		}
		currentArg.WriteByte(char); inArg = true
	}
	if inArg { args = append(args, currentArg.String()) }
	return args
}