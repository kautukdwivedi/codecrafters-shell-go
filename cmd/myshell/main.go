package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/chzyer/readline"
)

// ==========================================
// 1. Autocompletion Logic
// ==========================================

type ShellCompleter struct {
	lastLine string
	tabCount int
}

func (c *ShellCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	currentLine := string(line)
	if currentLine == c.lastLine { c.tabCount++ } else { c.lastLine = currentLine; c.tabCount = 1 }

	var matches []string
	start := pos
	for start > 0 && line[start-1] != ' ' { start-- }
	prefix := string(line[start:pos])

	// --- UPDATED: Added "history" to builtins ---
	builtins := []string{"echo", "exit", "type", "pwd", "cd", "history"}
	for _, b := range builtins { if strings.HasPrefix(b, prefix) { matches = append(matches, b) } }

	envPath := os.Getenv("PATH")
	paths := filepath.SplitList(envPath)
	seen := make(map[string]bool)
	for _, m := range matches { seen[m] = true }

	for _, dir := range paths {
		files, err := os.ReadDir(dir)
		if err != nil { continue }
		for _, file := range files {
			name := file.Name()
			if strings.HasPrefix(name, prefix) {
				if seen[name] { continue }
				info, err := file.Info()
				if err != nil { continue }
				if info.Mode()&0111 != 0 { matches = append(matches, name); seen[name] = true }
			}
		}
	}
	sort.Strings(matches)

	if len(matches) == 0 { fmt.Print("\007"); return nil, 0 }
	lcp := matches[0]
	for _, m := range matches { for !strings.HasPrefix(m, lcp) { lcp = lcp[:len(lcp)-1] } }
	if len(matches) == 1 && matches[0] == lcp {
		if len(lcp) >= len(prefix) {
			suffix := lcp[len(prefix):] + " "
			c.lastLine = currentLine + suffix; c.tabCount = 0
			return [][]rune{[]rune(suffix)}, 0
		}
	}
	if len(lcp) > len(prefix) {
		suffix := lcp[len(prefix):]
		c.lastLine = currentLine + suffix; c.tabCount = 0
		return [][]rune{[]rune(suffix)}, 0
	}
	if c.tabCount == 1 { fmt.Print("\007"); return nil, 0 } else {
		fmt.Print("\n"); fmt.Print(strings.Join(matches, "  ")); fmt.Print("\n"); fmt.Print("$ " + currentLine)
		c.tabCount = 0; return nil, 0
	}
}

// ==========================================
// 2. Parser Logic (Unchanged)
// ==========================================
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
		if char == '|' && !inSingleQuotes && !inDoubleQuotes {
			if inArg { args = append(args, currentArg.String()); currentArg.Reset(); inArg = false }
			args = append(args, "|")
			continue
		}
		if unicode.IsSpace(rune(char)) {
			if inArg { args = append(args, currentArg.String()); currentArg.Reset(); inArg = false }
			continue
		}
		currentArg.WriteByte(char); inArg = true
	}
	if inArg { args = append(args, currentArg.String()) }
	return args
}

func parseCommandSettings(parts []string) (cleanedArgs []string, stdout io.Writer, stderr io.Writer, filesToClose []*os.File) {
	stdout = os.Stdout
	stderr = os.Stderr
	skipNext := false
	for i, part := range parts {
		if skipNext { skipNext = false; continue }
		if part == ">" || part == "1>" {
			if i+1 < len(parts) {
				f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
				if err == nil { stdout = f; filesToClose = append(filesToClose, f) }
				skipNext = true
			}
		} else if part == ">>" || part == "1>>" {
			if i+1 < len(parts) {
				f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
				if err == nil { stdout = f; filesToClose = append(filesToClose, f) }
				skipNext = true
			}
		} else if part == "2>" {
			if i+1 < len(parts) {
				f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
				if err == nil { stderr = f; filesToClose = append(filesToClose, f) }
				skipNext = true
			}
		} else if part == "2>>" {
			if i+1 < len(parts) {
				f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
				if err == nil { stderr = f; filesToClose = append(filesToClose, f) }
				skipNext = true
			}
		} else { cleanedArgs = append(cleanedArgs, part) }
	}
	return
}

// ==========================================
// 3. Execution Helper
// ==========================================

// --- UPDATED: runCmd now accepts commandHistory to print it ---
func runCmd(args []string, commandHistory []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) *exec.Cmd {
	if len(args) == 0 { return nil }
	command := args[0]
	cmdArgs := args[1:]

	switch command {
	case "exit": os.Exit(0); return nil
	case "echo": fmt.Fprintln(stdout, strings.Join(cmdArgs, " ")); return nil
	case "pwd": dir, _ := os.Getwd(); fmt.Fprintln(stdout, dir); return nil
	case "cd":
		if len(cmdArgs) > 0 {
			path := cmdArgs[0]
			if path == "~" { path = os.Getenv("HOME") }
			if err := os.Chdir(path); err != nil { fmt.Fprintf(stdout, "cd: %s: No such file or directory\n", path) }
		}
		return nil
	
	// --- NEW: History Builtin ---
	case "history":
		startIdx := 0
		// Handle "history <n>"
		if len(cmdArgs) > 0 {
			n, err := strconv.Atoi(cmdArgs[0])
			if err == nil && n < len(commandHistory) {
				startIdx = len(commandHistory) - n
			}
		}
		
		for i := startIdx; i < len(commandHistory); i++ {
			// Format: "    1  command" (Right aligned index, 2 spaces, command)
			fmt.Fprintf(stdout, "%5d  %s\n", i+1, commandHistory[i])
		}
		return nil

	case "type":
		if len(cmdArgs) > 0 {
			cmdToCheck := cmdArgs[0]
			switch cmdToCheck {
			// --- UPDATED: Added history to builtins list ---
			case "echo", "exit", "type", "pwd", "cd", "history":
				fmt.Fprintf(stdout, "%s is a shell builtin\n", cmdToCheck)
			default:
				envPath := os.Getenv("PATH")
				pathList := filepath.SplitList(envPath)
				found := false
				for _, dir := range pathList {
					fullPath := filepath.Join(dir, cmdToCheck)
					fileInfo, err := os.Stat(fullPath)
					if err == nil {
						mode := fileInfo.Mode()
						if !mode.IsDir() && mode&0111 != 0 { fmt.Fprintf(stdout, "%s is %s\n", cmdToCheck, fullPath); found = true; break }
					}
				}
				if !found { fmt.Fprintf(stdout, "%s: not found\n", cmdToCheck) }
			}
		}
		return nil
	default:
		cmd := exec.Command(command, cmdArgs...)
		cmd.Stdin = stdin
		cmd.Stdout = stdout
		cmd.Stderr = stderr
		if err := cmd.Start(); err != nil {
			fmt.Fprintf(stderr, "%s: command not found\n", command)
			return nil
		}
		return cmd
	}
}

// ==========================================
// 4. Main Loop
// ==========================================

func main() {
	completer := &ShellCompleter{}
	l, err := readline.NewEx(&readline.Config{
		Prompt: "$ ", AutoComplete: completer, InterruptPrompt: "^C", EOFPrompt: "exit",
		Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr,
		HistorySearchFold: true, VimMode: false,
		// History is enabled by default in memory if HistoryFile is empty.
	})
	if err != nil { panic(err) }
	defer l.Close()

	// --- NEW: Command History Tracker ---
	var commandHistory []string

	for {
		line, err := l.Readline()
		if err == readline.ErrInterrupt { if len(line) == 0 { break } else { continue } } else if err == io.EOF { break }

		input := strings.TrimSpace(line)
		if input == "" { continue }

		// --- NEW: Append to History ---
		// We add the raw input to our history slice to print later.
		// (The readline library adds it to its own internal history for Up/Down arrows automatically)
		commandHistory = append(commandHistory, input)

		parts := parseInput(input)
		if len(parts) == 0 { continue }

		var commands [][]string
		var currentCmd []string
		for _, p := range parts {
			if p == "|" { commands = append(commands, currentCmd); currentCmd = nil } else { currentCmd = append(currentCmd, p) }
		}
		commands = append(commands, currentCmd)

		var cmdsToWait []*exec.Cmd
		var previousPipe io.ReadCloser

		for i, cmdParts := range commands {
			args, stdoutDest, stderrDest, filesToClose := parseCommandSettings(cmdParts)
			var stdinSource io.Reader
			if i == 0 { stdinSource = os.Stdin } else { stdinSource = previousPipe }

			var currentStdout io.Writer
			var nextPipeReader io.ReadCloser
			var nextPipeWriter io.WriteCloser
			var err error
			isLast := (i == len(commands)-1)

			if !isLast {
				nextPipeReader, nextPipeWriter, err = os.Pipe()
				if err != nil { fmt.Fprintln(os.Stderr, "Pipe error:", err); break }
				currentStdout = nextPipeWriter
			} else { currentStdout = stdoutDest }

			if stdoutDest != os.Stdout { currentStdout = stdoutDest }

			// --- UPDATED: Pass commandHistory to runCmd ---
			cmdObj := runCmd(args, commandHistory, stdinSource, currentStdout, stderrDest)

			for _, f := range filesToClose { f.Close() }
			if i > 0 { previousPipe.Close() }
			if !isLast { nextPipeWriter.Close(); previousPipe = nextPipeReader }
			if cmdObj != nil { cmdsToWait = append(cmdsToWait, cmdObj) }
		}
		for _, cmd := range cmdsToWait { cmd.Wait() }
	}
}