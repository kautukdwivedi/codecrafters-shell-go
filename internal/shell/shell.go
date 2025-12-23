package shell

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/chzyer/readline"
	
	"github.com/codecrafters-io/shell-starter-go/internal/completer"
	"github.com/codecrafters-io/shell-starter-go/internal/history"
	"github.com/codecrafters-io/shell-starter-go/internal/parser"
)

type Shell struct {
	History  *history.Manager
	Running  bool
	builtins map[string]func(*Context, []string) error
}

func New() *Shell {
	s := &Shell{
		History: history.New(),
		Running: true,
	}
	s.registerBuiltins()
	return s
}

// Start launches the REPL loop.
func (s *Shell) Start() {
	// Load history on startup if env var is set
	histFile := os.Getenv("HISTFILE")
	if histFile != "" {
		s.History.Load(histFile)
	}

	rl, err := readline.NewEx(&readline.Config{
		Prompt:            "$ ",
		AutoComplete:      completer.New(),
		InterruptPrompt:   "^C",
		EOFPrompt:         "exit",
		HistorySearchFold: true,
		Stdin:             os.Stdin,
		Stdout:            os.Stdout,
		Stderr:            os.Stderr,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error init readline: %v\n", err)
		return
	}
	defer rl.Close()

	for s.Running {
		line, err := rl.Readline()
		if err == readline.ErrInterrupt {
			if len(line) == 0 {
				break
			} else {
				continue
			}
		} else if err == io.EOF {
			break
		}

		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}

		s.History.Add(input)
		s.ExecutePipeline(input)
	}

	// Save history on exit
	if histFile != "" {
		s.History.Write(histFile)
	}
}

// ExecutePipeline coordinates the parsing and execution of commands (including pipes).
func (s *Shell) ExecutePipeline(input string) {
	tokens := parser.Parse(input)
	if len(tokens) == 0 {
		return
	}

	// Split by Pipe
	var stages [][]string
	var currentStage []string
	for _, token := range tokens {
		if token == "|" {
			stages = append(stages, currentStage)
			currentStage = nil
		} else {
			currentStage = append(currentStage, token)
		}
	}
	stages = append(stages, currentStage)

	var cmdsToWait []*exec.Cmd
	var prevPipe io.ReadCloser

	// Run stages
	for i, stageParts := range stages {
		// Create base context
		ctx := &Context{
			Shell:  s,
			Stdin:  os.Stdin,
			Stdout: os.Stdout,
			Stderr: os.Stderr,
		}

		// Connect Input (Pipe or Stdin)
		if i > 0 {
			ctx.Stdin = prevPipe
		}

		// Handle Output Piping
		var nextPipeWriter io.WriteCloser
		isLast := i == len(stages)-1

		if !isLast {
			r, w, err := os.Pipe()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Pipe error: %v\n", err)
				return
			}
			ctx.Stdout = w
			prevPipe = r
			nextPipeWriter = w
		}

		// Handle Redirections (Overrides pipe if present)
		args, filesToClose := s.parseRedirections(stageParts, ctx)

		// Run
		cmd := s.runCommand(ctx, args)

		// Cleanup
		for _, f := range filesToClose {
			f.Close()
		}
		
		// Close pipe ends
		if i > 0 {
			// Done reading from previous
			// (Use type assertion or just close if it's an os.File/Pipe)
			if c, ok := ctx.Stdin.(io.Closer); ok && ctx.Stdin != os.Stdin {
				c.Close()
			}
		}
		if nextPipeWriter != nil {
			// Done writing (must close so next command sees EOF)
			nextPipeWriter.Close()
		}

		if cmd != nil {
			cmdsToWait = append(cmdsToWait, cmd)
		}
	}

	for _, cmd := range cmdsToWait {
		cmd.Wait()
	}
}

func (s *Shell) parseRedirections(parts []string, ctx *Context) (cleanArgs []string, files []*os.File) {
	skipNext := false
	for i, part := range parts {
		if skipNext {
			skipNext = false
			continue
		}

		// Check for redirection tokens
		if part == ">" || part == "1>" || part == ">>" || part == "1>>" || part == "2>" || part == "2>>" {
			if i+1 >= len(parts) {
				continue
			}
			path := parts[i+1]
			
			flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
			if strings.Contains(part, ">>") {
				flags = os.O_WRONLY | os.O_CREATE | os.O_APPEND
			}

			f, err := os.OpenFile(path, flags, 0644)
			if err != nil {
				fmt.Fprintf(ctx.Stderr, "Error opening file %s: %v\n", path, err)
				skipNext = true
				continue
			}
			files = append(files, f)

			if strings.HasPrefix(part, "2") {
				ctx.Stderr = f
			} else {
				ctx.Stdout = f
			}
			skipNext = true
		} else {
			cleanArgs = append(cleanArgs, part)
		}
	}
	return
}

func (s *Shell) runCommand(ctx *Context, args []string) *exec.Cmd {
	if len(args) == 0 {
		return nil
	}
	name := args[0]
	cmdArgs := args[1:]

	// 1. Builtin?
	if builtin, ok := s.builtins[name]; ok {
		if err := builtin(ctx, cmdArgs); err != nil {
			fmt.Fprintf(ctx.Stderr, "%s: %v\n", name, err)
		}
		return nil
	}

	// 2. External
	cmd := exec.Command(name, cmdArgs...)
	cmd.Stdin = ctx.Stdin
	cmd.Stdout = ctx.Stdout
	cmd.Stderr = ctx.Stderr
	if err := cmd.Start(); err != nil {
		// Only print "command not found" if it's not a path error?
		// Usually "command not found" is appropriate here.
		fmt.Fprintf(ctx.Stderr, "%s: command not found\n", name)
		return nil
	}
	return cmd
}