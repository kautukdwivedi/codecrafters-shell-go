# MyShell

A robust, POSIX-compliant shell implementation written in Go (`github.com/codecrafters-io/shell-starter-go`). This project demonstrates advanced system programming concepts including process management, pipeline orchestration, signal handling, and raw terminal I/O.

## 🚀 Features

### Core Capabilities
* **Command Execution**: Seamlessly runs both external executables (e.g., `ls`, `grep`) and internal shell builtins.
* **Pipelines**: Full support for multi-stage pipelines to chain commands (e.g., `ls -la | grep "test" | wc -l`).
* **Quoting**: robust handling of single quotes `'`, double quotes `"`, and backslash escapes `\` for handling arguments with spaces or special characters.

### Built-in Commands
* `cd`: Change directory (supports absolute paths, relative paths, and `~`).
* `pwd`: Print current working directory.
* `echo`: Print arguments to standard output.
* `type`: Identify if a command is a builtin or executable (and print its path).
* `exit`: Terminate the shell session.
* `history`: View and manage command history.

### I/O Redirection
* **Standard Output**:
    * Overwrite: `>` or `1>`
    * Append: `>>` or `1>>`
* **Standard Error**:
    * Overwrite: `2>`
    * Append: `2>>`

### Productivity
* **Autocompletion**: Context-aware Tab completion for:
    * Builtin commands.
    * Executables found in the system `PATH`.
* **Command History**:
    * **Navigation**: Up/Down arrow keys to cycle through previous commands.
    * **Persistence**: Saves history to a file (via `HISTFILE`) to persist across sessions.
    * **Management**:
        * `history`: List executed commands.
        * `history <n>`: Show the last `n` commands.
        * `history -w <file>`: Write current history to a file.
        * `history -r <file>`: Read history from a file.
        * `history -a <file>`: Append new commands to a file.

## 🔮 Roadmap (Future Additions)

We are actively working on extending the shell's capabilities. Planned features include:

* **Aliases**: Support for `alias` and `unalias` builtins to create shortcuts for commands.
* **Variable Interpolation**: Support for `${VAR}` syntax to access environment variables.
* **Path Autocompletion**: Smart tab-completion for file paths and directories.
* **Job Control**: Background process management using `&`, `jobs`, `fg`, and `bg`.
* **Script Execution**: Ability to run shell scripts (`.sh`) containing multiple commands and control structures.
* **Profiles**: Loading configuration from `~/.profile` or `~/.shellrc` on startup.
* **Exit Codes**: Accessing the status of the last command via `$?`.
* **Brace Expansion**: Generating patterns like `{a,b,c}` or `{1..5}`.
* **Input Redirection**: Feeding file contents to commands using `<`.

## 🛠️ Installation

### Prerequisites
* [Go 1.22+](https://go.dev/dl/) installed.

### Setup

1.  **Clone the repository**:
    ```bash
    git clone [https://github.com/codecrafters-io/shell-starter-go.git](https://github.com/codecrafters-io/shell-starter-go.git)
    cd shell-starter-go
    ```

2.  **Install dependencies**:
    ```bash
    go mod tidy
    ```

3.  **Build the run the shell**:
    ```bash
    ./myshell.sh
    ```