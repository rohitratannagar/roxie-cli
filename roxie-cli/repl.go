package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/chzyer/readline"
)

const (
	ansiReset   = "\033[0m"
	ansiCyan    = "\033[36m"
	ansiMagenta = "\033[35m"
	ansiRed     = "\033[31m"
)

func startREPL() error {
	fmt.Println(colorize("Welcome to the Roxie CLI!", ansiCyan))

	historyFile, err := historyFilePath()
	if err != nil {
		return fmt.Errorf("failed to resolve history file path: %w", err)
	}

	initialPrompt, err := currentPrompt()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}

	rl, err := readline.NewEx(&readline.Config{
		Prompt:       initialPrompt,
		HistoryFile:  historyFile,
		AutoComplete: nil,
	})
	if err != nil {
		return fmt.Errorf("failed to start repl: %w", err)
	}
	defer rl.Close()

	for {
		text, err := rl.Readline()
		if err == readline.ErrInterrupt {
			fmt.Println()
			rl.SetPrompt(mustPrompt())
			continue
		}
		if err == io.EOF {
			fmt.Println()
			return nil
		}
		if err != nil {
			printError(fmt.Errorf("read error: %w", err))
			continue
		}

		line := strings.TrimSpace(text)
		if line == "" {
			continue
		}

		if err := executeInputLine(line); err != nil {
			printError(err)
		}

		prompt, promptErr := currentPrompt()
		if promptErr != nil {
			printError(fmt.Errorf("failed to update prompt: %w", promptErr))
			continue
		}
		rl.SetPrompt(prompt)
		rl.Refresh()
	}
}

func mustPrompt() string {
	prompt, err := currentPrompt()
	if err != nil {
		return "rx :) "
	}
	return prompt
}

func executeInputLine(line string) error {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return nil
	}

	commandName := strings.ToLower(fields[0])
	args := fields[1:]
	availableCommands := getCommands()

	command, exists := availableCommands[commandName]
	if exists {
		return command.callback(args)
	}

	return runShellLine(line)
}

type command struct {
	name        string
	description string
	callback    func([]string) error
}

func getCommands() map[string]command {
	return map[string]command{
		"exit": {
			name:        "exit",
			description: "exit the program",
			callback:    commandExit,
		},
		"clear": {
			name:        "clear",
			description: "clear the screen",
			callback:    commandClear,
		},
		"cd": {
			name:        "cd",
			description: "change current directory",
			callback:    commandCD,
		},
		"pwd": {
			name:        "pwd",
			description: "print current directory",
			callback:    commandPWD,
		},
		"help": {
			name:        "help",
			description: "show available commands",
			callback:    commandHelp,
		},
		"developer": {
			name:        "developer",
			description: "show developer name",
			callback:    commandDeveloper,
		},

		"run": {
			name:        "run",
			description: "run a file or command",
			callback:    runCommand,
		},
		"fetch": {
			name:        "fetch",
			description: "fetch data from internet or local api with cache",
			callback:    commandFetch,
		},
	}
}

func historyFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".roxie-cli-history"), nil
}

func currentPrompt() (string, error) {
	if !supportsColor() {
		return "rx :) ", nil
	}
	return colorize("rx", ansiCyan) + " " + colorize(":)", ansiMagenta) + " ", nil
}

func runShellLine(line string) error {
	shell, shellArg, err := defaultShell()
	if err != nil {
		return err
	}

	cmd := exec.Command(shell, shellArg, line)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("command failed: %w", err)
	}

	return nil
}

func defaultShell() (string, string, error) {
	if runtime.GOOS == "windows" {
		powershellPath, err := exec.LookPath("powershell")
		if err != nil {
			return "", "", errors.New("powershell not found in PATH")
		}
		return powershellPath, "-Command", nil
	}

	if shellEnv := strings.TrimSpace(os.Getenv("SHELL")); shellEnv != "" {
		return shellEnv, "-c", nil
	}

	zshPath, err := exec.LookPath("zsh")
	if err == nil {
		return zshPath, "-c", nil
	}

	shPath, err := exec.LookPath("sh")
	if err != nil {
		return "", "", errors.New("no POSIX shell found in PATH")
	}
	return shPath, "-c", nil
}

func colorize(text, colorCode string) string {
	if !supportsColor() {
		return text
	}
	return colorCode + text + ansiReset
}

func supportsColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}

	term := strings.ToLower(strings.TrimSpace(os.Getenv("TERM")))
	if term == "" || term == "dumb" {
		return false
	}

	return true
}

func printError(err error) {
	if err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, colorize(err.Error(), ansiRed))
}
