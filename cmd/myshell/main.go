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

// --- ShellCompleter (Kept exactly as before) ---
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
	builtins := []string{"echo", "exit", "type", "pwd", "cd"}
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

// --- Helper: Parse Redirections ---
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
		} else {
			cleanedArgs = append(cleanedArgs, part)
		}
	}
	return
}

// --- Helper: Run a single command (Builtin or External) ---
// Returns an *exec.Cmd if an external process was started (so we can Wait() for it), or nil if it was a builtin.
func runCmd(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) *exec.Cmd {
	if len(args) == 0 { return nil }
	command := args[0]
	cmdArgs := args[1:]

	switch command {
	case "exit":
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
			if path == "~" { path = os.Getenv("HOME") }
			if err := os.Chdir(path); err != nil { fmt.Fprintf(stdout, "cd: %s: No such file or directory\n", path) }
		}
		return nil
	case "type":
		if len(cmdArgs) > 0 {
			cmdToCheck := cmdArgs[0]
			switch cmdToCheck {
			case "echo", "exit", "type", "pwd", "cd": fmt.Fprintf(stdout, "%s is a shell builtin\n", cmdToCheck)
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
		// External Command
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

func main() {
	completer := &ShellCompleter{}
	l, err := readline.NewEx(&readline.Config{
		Prompt: "$ ", AutoComplete: completer, InterruptPrompt: "^C", EOFPrompt: "exit",
		Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr,
		HistorySearchFold: true, VimMode: false,
	})
	if err != nil { panic(err) }
	defer l.Close()

	for {
		line, err := l.Readline()
		if err == readline.ErrInterrupt { if len(line) == 0 { break } else { continue } } else if err == io.EOF { break }

		input := strings.TrimSpace(line)
		if input == "" { continue }

		parts := parseInput(input)
		if len(parts) == 0 { continue }

		// 1. Split commands by Pipe (|)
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

		// 2. Setup Loop
		var cmdsToWait []*exec.Cmd
		var previousPipe io.ReadCloser // Output of the previous command
		
		for i, cmdParts := range commands {
			// Parse redirections (>, >>, 2>)
			args, stdoutDest, stderrDest, filesToClose := parseCommandSettings(cmdParts)
			
			// Setup Input
			var stdinSource io.Reader
			if i == 0 {
				stdinSource = os.Stdin // First command reads from user/terminal
			} else {
				stdinSource = previousPipe // Others read from previous pipe
			}

			// Setup Output
			var currentStdout io.Writer
			var nextPipeReader io.ReadCloser
			var nextPipeWriter io.WriteCloser
			var err error

			isLast := (i == len(commands)-1)

			if !isLast {
				// If not the last command, we pipe to the next one.
				// We create an OS pipe.
				// writer goes to current command's stdout.
				// reader becomes 'previousPipe' for the next iteration.
				nextPipeReader, nextPipeWriter, err = os.Pipe()
				if err != nil { fmt.Fprintln(os.Stderr, "Pipe error:", err); break }
				currentStdout = nextPipeWriter
			} else {
				// Last command writes to the parsed destination (usually stdout, or a file)
				currentStdout = stdoutDest 
			}

			// Override if user explicitly redirected stdout (e.g. echo hello > file | wc)
			// (Though arguably, pipe takes precedence in most shells, but we respect file redirect if present)
			if stdoutDest != os.Stdout {
				currentStdout = stdoutDest
			}

			// 3. RUN
			// Note: We close the write-end of the pipe AFTER the command starts,
			// or immediately if it's a builtin that finished synchronously.
			
			cmdObj := runCmd(args, stdinSource, currentStdout, stderrDest)
			
			// Cleanup: Close files for this command
			// For external commands, we might need to keep them open? 
			// Actually, runCmd passes the FD. We can close our handle if Start() duped it.
			// But Go's exec.Command handles usually shouldn't be closed until Wait?
			// To be safe, we defer closing until loop end or handle carefully.
			// For this simple shell, closing immediately after Start often works because Cmd dupes.
			for _, f := range filesToClose { f.Close() }

			// Handle Piping Cleanup
			if i > 0 {
				// Close the READ end of the previous pipe, we are done reading from it.
				previousPipe.Close()
			}

			if !isLast {
				// We must close the WRITE end of the pipe we just gave to the command.
				// If we don't, the next command will never see EOF because we (the shell) still hold the writer open.
				if cmdObj == nil {
					// Builtin finished immediately. Close pipe now so next cmd sees EOF.
					nextPipeWriter.Close()
				} else {
					// External command running. We (the parent) don't need the write end.
					nextPipeWriter.Close()
				}
				// Save read end for next iteration
				previousPipe = nextPipeReader
			}

			if cmdObj != nil {
				cmdsToWait = append(cmdsToWait, cmdObj)
			}
		}

		// 4. Wait for all external processes
		for _, cmd := range cmdsToWait {
			cmd.Wait()
		}
	}
}

// (parseInput kept same)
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