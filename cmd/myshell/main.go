package main

import (
	"bufio"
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
// 1. History Manager
// ==========================================

type HistoryManager struct {
	Entries []string
	// Index of the last command that was appended to a file via 'history -a'
	LastAppendedIdx int
}

func NewHistoryManager() *HistoryManager {
	return &HistoryManager{
		Entries:         []string{},
		LastAppendedIdx: 0,
	}
}

func (h *HistoryManager) Add(cmd string) {
	h.Entries = append(h.Entries, cmd)
}

// Load reads lines from a file and appends them to the in-memory history.
// Used for 'history -r' and startup loading.
func (h *HistoryManager) Load(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // It's fine if the file doesn't exist yet
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		h.Entries = append(h.Entries, scanner.Text())
	}
	// When we load history from a file, we usually assume these are "saved",
	// but for 'history -a' tracking, we might reset the tracking index
	// or assume these are old. The spec implies 'history -a' appends commands
	// executed *since the last time*.
	// For simplicity, we assume loaded commands count as "processed" for -a
	// so we don't duplicate them if we run -a immediately.
	h.LastAppendedIdx = len(h.Entries)
	return scanner.Err()
}

// Write saves the entire in-memory history to a file (Overwrite).
// Used for 'history -w' and exit saving.
func (h *HistoryManager) Write(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, cmd := range h.Entries {
		if _, err := file.WriteString(cmd + "\n"); err != nil {
			return err
		}
	}
	return nil
}

// Append writes only *new* commands to the file.
// Used for 'history -a'.
func (h *HistoryManager) Append(path string) error {
	// If nothing new, do nothing
	if h.LastAppendedIdx >= len(h.Entries) {
		return nil
	}

	// Open for appending, create if not exists
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	// Write only entries from LastAppendedIdx onwards
	for i := h.LastAppendedIdx; i < len(h.Entries); i++ {
		if _, err := file.WriteString(h.Entries[i] + "\n"); err != nil {
			return err
		}
	}

	// Update the index so next time we only append fresher commands
	h.LastAppendedIdx = len(h.Entries)
	return nil
}

// ==========================================
// 2. Autocompletion Logic
// ==========================================

type ShellCompleter struct {
	lastLine string
	tabCount int
}

func (c *ShellCompleter) Do(line []rune, pos int) (newLine [][]rune, length int) {
	currentLine := string(line)
	if currentLine == c.lastLine {
		c.tabCount++
	} else {
		c.lastLine = currentLine
		c.tabCount = 1
	}

	var matches []string
	start := pos
	for start > 0 && line[start-1] != ' ' {
		start--
	}
	prefix := string(line[start:pos])

	builtins := []string{"echo", "exit", "type", "pwd", "cd", "history"}
	for _, b := range builtins {
		if strings.HasPrefix(b, prefix) {
			matches = append(matches, b)
		}
	}

	envPath := os.Getenv("PATH")
	paths := filepath.SplitList(envPath)
	seen := make(map[string]bool)
	for _, m := range matches {
		seen[m] = true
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
					matches = append(matches, name)
					seen[name] = true
				}
			}
		}
	}
	sort.Strings(matches)

	if len(matches) == 0 {
		fmt.Print("\007")
		return nil, 0
	}

	lcp := matches[0]
	for _, m := range matches {
		for !strings.HasPrefix(m, lcp) {
			lcp = lcp[:len(lcp)-1]
		}
	}

	if len(matches) == 1 && matches[0] == lcp {
		if len(lcp) >= len(prefix) {
			suffix := lcp[len(prefix):] + " "
			c.lastLine = currentLine + suffix
			c.tabCount = 0
			return [][]rune{[]rune(suffix)}, 0
		}
	}

	if len(lcp) > len(prefix) {
		suffix := lcp[len(prefix):]
		c.lastLine = currentLine + suffix
		c.tabCount = 0
		return [][]rune{[]rune(suffix)}, 0
	}

	if c.tabCount == 1 {
		fmt.Print("\007")
		return nil, 0
	} else {
		fmt.Print("\n")
		fmt.Print(strings.Join(matches, "  "))
		fmt.Print("\n")
		fmt.Print("$ " + currentLine)
		c.tabCount = 0
		return nil, 0
	}
}

// ==========================================
// 3. Parser Logic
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
		if char == '|' && !inSingleQuotes && !inDoubleQuotes {
			if inArg {
				args = append(args, currentArg.String())
				currentArg.Reset()
				inArg = false
			}
			args = append(args, "|")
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

func parseCommandSettings(parts []string) (cleanedArgs []string, stdout io.Writer, stderr io.Writer, filesToClose []*os.File) {
	stdout = os.Stdout
	stderr = os.Stderr
	skipNext := false
	for i, part := range parts {
		if skipNext {
			skipNext = false
			continue
		}
		if part == ">" || part == "1>" {
			if i+1 < len(parts) {
				f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
				if err == nil {
					stdout = f
					filesToClose = append(filesToClose, f)
				}
				skipNext = true
			}
		} else if part == ">>" || part == "1>>" {
			if i+1 < len(parts) {
				f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
				if err == nil {
					stdout = f
					filesToClose = append(filesToClose, f)
				}
				skipNext = true
			}
		} else if part == "2>" {
			if i+1 < len(parts) {
				f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
				if err == nil {
					stderr = f
					filesToClose = append(filesToClose, f)
				}
				skipNext = true
			}
		} else if part == "2>>" {
			if i+1 < len(parts) {
				f, err := os.OpenFile(parts[i+1], os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
				if err == nil {
					stderr = f
					filesToClose = append(filesToClose, f)
				}
				skipNext = true
			}
		} else {
			cleanedArgs = append(cleanedArgs, part)
		}
	}
	return
}

// ==========================================
// 4. Execution Helper
// ==========================================

func runCmd(args []string, history *HistoryManager, stdin io.Reader, stdout io.Writer, stderr io.Writer) *exec.Cmd {
	if len(args) == 0 {
		return nil
	}
	command := args[0]
	cmdArgs := args[1:]

	switch command {
	case "exit":
		// Handle exit saving in main loop to ensure clean shutdown
		os.Exit(0)
		return nil

	case "echo":
		fmt.Fprintln(stdout, strings.Join(cmdArgs, " "))
		return nil

	case "pwd":
		dir, _ := os.Getwd()
		fmt.Fprintln(stdout, dir)
		return nil

	case "cd":
		if len(cmdArgs) > 0 {
			path := cmdArgs[0]
			if path == "~" {
				path = os.Getenv("HOME")
			}
			if err := os.Chdir(path); err != nil {
				fmt.Fprintf(stdout, "cd: %s: No such file or directory\n", path)
			}
		}
		return nil

	case "history":
		// Flag parsing for history
		// Allowed: -r <file>, -w <file>, -a <file>, <n>, or nothing
		if len(cmdArgs) > 0 {
			arg := cmdArgs[0]

			if arg == "-r" {
				if len(cmdArgs) > 1 {
					path := cmdArgs[1]
					if err := history.Load(path); err != nil {
						fmt.Fprintf(stderr, "history: %v\n", err)
					}
				}
				return nil
			}

			if arg == "-w" {
				if len(cmdArgs) > 1 {
					path := cmdArgs[1]
					if err := history.Write(path); err != nil {
						fmt.Fprintf(stderr, "history: %v\n", err)
					}
				}
				return nil
			}

			if arg == "-a" {
				if len(cmdArgs) > 1 {
					path := cmdArgs[1]
					if err := history.Append(path); err != nil {
						fmt.Fprintf(stderr, "history: %v\n", err)
					}
				}
				return nil
			}
		}

		// Display logic (Default)
		startIdx := 0
		if len(cmdArgs) > 0 {
			// Try parsing as integer for "history <n>"
			n, err := strconv.Atoi(cmdArgs[0])
			if err == nil && n < len(history.Entries) {
				startIdx = len(history.Entries) - n
			}
		}

		for i := startIdx; i < len(history.Entries); i++ {
			fmt.Fprintf(stdout, "%5d  %s\n", i+1, history.Entries[i])
		}
		return nil

	case "type":
		if len(cmdArgs) > 0 {
			cmdToCheck := cmdArgs[0]
			switch cmdToCheck {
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
						if !mode.IsDir() && mode&0111 != 0 {
							fmt.Fprintf(stdout, "%s is %s\n", cmdToCheck, fullPath)
							found = true
							break
						}
					}
				}
				if !found {
					fmt.Fprintf(stdout, "%s: not found\n", cmdToCheck)
				}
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
// 5. Main Loop
// ==========================================

func main() {
	completer := &ShellCompleter{}
	l, err := readline.NewEx(&readline.Config{
		Prompt:            "$ ",
		AutoComplete:      completer,
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
		Stdin:             os.Stdin,
		Stdout:            os.Stdout,
		Stderr:            os.Stderr,
		HistorySearchFold: true,
		VimMode:           false,
	})
	if err != nil {
		panic(err)
	}
	defer l.Close()

	// --- History Initialization ---
	hist := NewHistoryManager()

	// Load from HISTFILE on startup if exists
	histFile := os.Getenv("HISTFILE")
	if histFile != "" {
		hist.Load(histFile)
	}

	for {
		line, err := l.Readline()
		if err == readline.ErrInterrupt {
			if len(line) == 0 {
				break
			} else {
				continue
			}
		} else if err == io.EOF {
			// Handle Exit on EOF
			break
		}

		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}

		// Add to History
		hist.Add(input)

		parts := parseInput(input)
		if len(parts) == 0 {
			continue
		}

		// Handle explicit exit command to ensure saving
		if parts[0] == "exit" {
			break
		}

		// Pipeline Handling
		var commands [][]string
		var currentCmd []string
		for _, p := range parts {
			if p == "|" {
				commands = append(commands, currentCmd)
				currentCmd = nil
			} else {
				currentCmd = append(currentCmd, p)
			}
		}
		commands = append(commands, currentCmd)

		var cmdsToWait []*exec.Cmd
		var previousPipe io.ReadCloser

		for i, cmdParts := range commands {
			args, stdoutDest, stderrDest, filesToClose := parseCommandSettings(cmdParts)
			var stdinSource io.Reader
			if i == 0 {
				stdinSource = os.Stdin
			} else {
				stdinSource = previousPipe
			}

			var currentStdout io.Writer
			var nextPipeReader io.ReadCloser
			var nextPipeWriter io.WriteCloser
			var err error
			isLast := (i == len(commands)-1)

			if !isLast {
				nextPipeReader, nextPipeWriter, err = os.Pipe()
				if err != nil {
					fmt.Fprintln(os.Stderr, "Pipe error:", err)
					break
				}
				currentStdout = nextPipeWriter
			} else {
				currentStdout = stdoutDest
			}

			if stdoutDest != os.Stdout {
				currentStdout = stdoutDest
			}

			cmdObj := runCmd(args, hist, stdinSource, currentStdout, stderrDest)

			for _, f := range filesToClose {
				f.Close()
			}
			if i > 0 {
				previousPipe.Close()
			}
			if !isLast {
				nextPipeWriter.Close()
				previousPipe = nextPipeReader
			}
			if cmdObj != nil {
				cmdsToWait = append(cmdsToWait, cmdObj)
			}
		}
		for _, cmd := range cmdsToWait {
			cmd.Wait()
		}
	}

	// --- Exit Cleanup: Save History ---
	if histFile != "" {
		// Instructions for HISTFILE on exit imply saving the history.
		// Standard behavior is usually overwriting unless append mode is on.
		// Given the `history -w` test cases, we will use Write (overwrite)
		// to ensure the file exactly matches the session + previously loaded content.
		hist.Write(histFile)
	}
}