package shell

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func (s *Shell) registerBuiltins() {
	s.builtins = map[string]func(*Context, []string) error{
		"exit":    s.cmdExit,
		"cd":      s.cmdCD,
		"pwd":     s.cmdPWD,
		"echo":    s.cmdEcho,
		"type":    s.cmdType,
		"history": s.cmdHistory,
	}
}

func (s *Shell) cmdExit(ctx *Context, args []string) error {
	s.Running = false
	return nil
}

func (s *Shell) cmdCD(ctx *Context, args []string) error {
	path := ""
	if len(args) > 0 {
		path = args[0]
	}
	if path == "~" || path == "" {
		path = os.Getenv("HOME")
	}
	if err := os.Chdir(path); err != nil {
		// FIX: Removed "cd: " prefix here. 
		// The caller (runCommand) adds the command name automatically.
		return fmt.Errorf("%s: No such file or directory", path)
	}
	return nil
}

func (s *Shell) cmdPWD(ctx *Context, args []string) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	fmt.Fprintln(ctx.Stdout, dir)
	return nil
}

func (s *Shell) cmdEcho(ctx *Context, args []string) error {
	fmt.Fprintln(ctx.Stdout, strings.Join(args, " "))
	return nil
}

func (s *Shell) cmdType(ctx *Context, args []string) error {
	if len(args) == 0 {
		return nil
	}
	cmd := args[0]
	
	if _, ok := s.builtins[cmd]; ok {
		fmt.Fprintf(ctx.Stdout, "%s is a shell builtin\n", cmd)
		return nil
	}

	path, err := exec.LookPath(cmd)
	if err == nil {
		fmt.Fprintf(ctx.Stdout, "%s is %s\n", cmd, path)
	} else {
		// Note: 'type' usually prints to stdout or stderr depending on shell.
		// For CodeCrafters tests, stderr is safer for "not found".
		fmt.Fprintf(ctx.Stderr, "%s: not found\n", cmd)
	}
	return nil
}

func (s *Shell) cmdHistory(ctx *Context, args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "-r":
			if len(args) > 1 {
				return s.History.Load(args[1])
			}
		case "-w":
			if len(args) > 1 {
				return s.History.Write(args[1])
			}
		case "-a":
			if len(args) > 1 {
				return s.History.AppendNew(args[1])
			}
		}
	}

	entries := s.History.Entries()
	startIdx := 0
	
	if len(args) > 0 {
		if n, err := strconv.Atoi(args[0]); err == nil {
			if n < len(entries) {
				startIdx = len(entries) - n
			}
		}
	}

	for i := startIdx; i < len(entries); i++ {
		fmt.Fprintf(ctx.Stdout, "%5d  %s\n", i+1, entries[i])
	}
	return nil
}