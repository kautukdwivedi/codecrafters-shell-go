package history

import (
	"bufio"
	"os"
)

type Manager struct {
	entries         []string
	lastAppendedIdx int
}

func New() *Manager {
	return &Manager{
		entries:         make([]string, 0),
		lastAppendedIdx: 0,
	}
}

// Add appends a new command to the in-memory history.
func (h *Manager) Add(cmd string) {
	if cmd == "" {
		return
	}
	h.entries = append(h.entries, cmd)
}

// Entries returns the complete history list.
func (h *Manager) Entries() []string {
	return h.entries
}

// Load reads lines from a file into memory (used for startup or 'history -r').
func (h *Manager) Load(path string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		h.entries = append(h.entries, scanner.Text())
	}
	// Assume loaded entries are "old" and shouldn't be re-appended by 'history -a'
	h.lastAppendedIdx = len(h.entries)
	return scanner.Err()
}

// Write saves the entire history to a file, overwriting it (used for 'history -w').
func (h *Manager) Write(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	for _, cmd := range h.entries {
		if _, err := file.WriteString(cmd + "\n"); err != nil {
			return err
		}
	}
	return nil
}

// AppendNew appends only new commands since the last Append/Load to the file (used for 'history -a').
func (h *Manager) AppendNew(path string) error {
	if h.lastAppendedIdx >= len(h.entries) {
		return nil
	}

	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	for i := h.lastAppendedIdx; i < len(h.entries); i++ {
		if _, err := file.WriteString(h.entries[i] + "\n"); err != nil {
			return err
		}
	}
	h.lastAppendedIdx = len(h.entries)
	return nil
}