package main

import (
	"fmt"
	"strings"
)

func commandHelp(args []string) error {
	fmt.Println("Available commands:")

	if len(args) > 1 {
		return fmt.Errorf("usage: help [command]")
	}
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
	for _, command := range availableCommands {
		fmt.Printf("%s - %s\n", command.name, command.description)
	}
	return nil
}
