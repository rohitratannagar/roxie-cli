package main

import (
	"fmt"
	"sort"
	"strings"
)

func commandHelp(args []string) error {
	if len(args) > 1 {
		return fmt.Errorf("usage: help [command]")
	}

	fmt.Println("Built-in commands:")

	if len(args) == 1 {
		commandName := strings.ToLower(args[0])
		command, exists := getCommands()[commandName]
		if !exists {
			return fmt.Errorf("command not found: %s", commandName)
		}
		fmt.Printf("%s - %s\n", command.name, command.description)
		return nil
	}

	availableCommands := getCommands()
	names := make([]string, 0, len(availableCommands))
	for name := range availableCommands {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		command := availableCommands[name]
		fmt.Printf("%s - %s\n", command.name, command.description)
	}

	fmt.Println("\nAny non-built-in input is executed by your system shell.")
	return nil
}
