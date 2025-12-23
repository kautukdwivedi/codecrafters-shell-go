package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/chzyer/readline"
)

type ShellCompleter struct{}

func (c *ShellCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	var matches []string
	
	// 1. Identify the prefix
	start := pos
	for start > 0 && line[start-1] != ' ' {
		start--
	}
	prefix := string(line[start:pos])

	// 2. Check Builtins
	// Note: We REMOVED the +" " here
	builtins := []string{"echo", "exit", "type", "pwd", "cd"}
	for _, b := range builtins {
		if strings.HasPrefix(b, prefix) {
			matches = append(matches, b) 
		}
	}

	// 3. Check Executables in PATH
	envPath := os.Getenv("PATH")
	paths := filepath.SplitList(envPath)
	
	seen := make(map[string]bool)
	for _, m := range matches {
		seen[strings.TrimSpace(m)] = true
	}

	for _, dir := range paths {
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		
		for _, file := range files {
			name := file.Name()
			if strings.HasPrefix(name, prefix) {
				if seen[name] {
					continue
				}
				
				info, err := file.Info()
				if err != nil {
					continue
				}
				if info.Mode()&0111 != 0 {
					// Note: We REMOVED the +" " here too
					matches = append(matches, name)
					seen[name] = true
				}
			}
		}
	}

	// 4. Sort alphabetically
	sort.Strings(matches)

	// --- NEW LOGIC: Handle Trailing Space ---
	// Only add a space if we have exactly ONE match.
	// This allows the readline library to perform LCP correctly on partial matches.
	if len(matches) == 1 {
		matches[0] = matches[0] + " "
	}

	// 5. Convert to [][]rune
	var result [][]rune
	for _, m := range matches {
		result = append(result, []rune(m))
	}

	return result, len(prefix)
}

func main() {
	completer := &ShellCompleter{}

	l, err := readline.NewEx(&readline.Config{
		Prompt:          "$ ",
		AutoComplete:    completer,
		InterruptPrompt: "^C",
		EOFPrompt:       "exit",
		HistorySearchFold: true,
		VimMode:         false,
	})
	if err != nil {
		panic(err)
	}
	defer l.Close()

	for {
		line, err := l.Readline()
		if err == readline.ErrInterrupt {
			if len(line) == 0 { break } else { continue }
		} else if err == io.EOF {
			break
		}

		input := strings.TrimSpace(line)
		if input == "" { continue }

		parts := parseInput(input)
		if len(parts) == 0 { continue }

		stdoutDest := os.Stdout
		stderrDest := os.Stderr
		var openFiles []*os.File

		var finalArgs []string
		skipNext := false

		for i, part := range parts {
			if skipNext { skipNext = false; continue }
			if part == ">" || part == "1>" {
				if i+1 < len(parts) {
					f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
					if err == nil { stdoutDest = f; openFiles = append(openFiles, f) }
					skipNext = true
				}
			} else if part == ">>" || part == "1>>" {
				if i+1 < len(parts) {
					f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
					if err == nil { stdoutDest = f; openFiles = append(openFiles, f) }
					skipNext = true
				}
			} else if part == "2>" {
				if i+1 < len(parts) {
					f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
					if err == nil { stderrDest = f; openFiles = append(openFiles, f) }
					skipNext = true
				}
			} else if part == "2>>" {
				if i+1 < len(parts) {
					f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
					if err == nil { stderrDest = f; openFiles = append(openFiles, f) }
					skipNext = true
				}
			} else {
				finalArgs = append(finalArgs, part)
			}
		}

		if len(finalArgs) == 0 { continue }
		command := finalArgs[0]
		args := finalArgs[1:]

		switch command {
		case "exit": os.Exit(0)
		case "echo": fmt.Fprintln(stdoutDest, strings.Join(args, " "))
		case "pwd": dir, _ := os.Getwd(); fmt.Fprintln(stdoutDest, dir)
		case "cd":
			if len(args) > 0 {
				path := args[0]
				if path == "~" { path = os.Getenv("HOME") }
				if err := os.Chdir(path); err != nil { fmt.Fprintf(stdoutDest, "cd: %s: No such file or directory\n", path) }
			}
		case "type":
			if len(args) > 0 {
				cmdToCheck := args[0]
				switch cmdToCheck {
				case "echo", "exit", "type", "pwd", "cd": fmt.Fprintf(stdoutDest, "%s is a shell builtin\n", cmdToCheck)
				default:
					envPath := os.Getenv("PATH")
					pathList := filepath.SplitList(envPath)
					found := false
					for _, dir := range pathList {
						fullPath := filepath.Join(dir, cmdToCheck)
						fileInfo, err := os.Stat(fullPath)
						if err == nil {
							mode := fileInfo.Mode()
							if !mode.IsDir() && mode&0111 != 0 { fmt.Fprintf(stdoutDest, "%s is %s\n", cmdToCheck, fullPath); found = true; break }
						}
					}
					if !found { fmt.Fprintf(stdoutDest, "%s: not found\n", cmdToCheck) }
				}
			}
		default:
			cmd := exec.Command(command, args...)
			cmd.Stdout = stdoutDest
			cmd.Stderr = stderrDest
			err := cmd.Run()
			if err != nil { if _, ok := err.(*exec.ExitError); !ok { fmt.Printf("%s: command not found\n", command) } }
		}
		for _, f := range openFiles { f.Close() }
	}
}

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