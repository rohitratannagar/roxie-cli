package main

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/chzyer/readline"
)

func startREPL() {
	fmt.Println("Welcome to the Roxie CLI!")
	rl, err := readline.NewEx(&readline.Config{
		Prompt:       ":)> --- ",
		HistoryFile:  filepath.Join(".", ".roxie-cli-history"),
		AutoComplete: nil,
	})
	if err != nil {
		fmt.Println("failed to start repl:", err)
		return
	}
	defer rl.Close()

	for {
		text, err := rl.Readline()
		if err == readline.ErrInterrupt {
			fmt.Println()
			return
		}
		if err == io.EOF {
			fmt.Println()
			return
		}
		if err != nil {
			fmt.Println("read error:", err)
			continue
		}

		cleaned := cleanInput(text)

		if len(cleaned) == 0 {
			continue
		}

		commandName := strings.ToLower(cleaned[0])
		args := cleaned[1:]
		availableCommands := getCommands()

		command, exists := availableCommands[commandName]
		if !exists {
			fmt.Println("Invalid command")
			continue
		}

		if err := command.callback(args); err != nil {
			fmt.Println(err)
		}
	}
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
		"help": {
			name:        "help",
			description: "show available commands",
			callback:    commandHelp,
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
func cleanInput(data string) []string {
	return strings.Fields(data)
}
