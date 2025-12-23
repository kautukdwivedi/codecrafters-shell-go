package shell

import (
	"io"
)

// Context holds the execution environment for a command.
// It allows piping stdio and accessing the main shell state.
type Context struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	Shell  *Shell
}