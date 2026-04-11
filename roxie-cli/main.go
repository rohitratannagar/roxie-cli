package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if err := runCLI(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, colorize(err.Error(), ansiRed))
		os.Exit(1)
	}
}

func runCLI(args []string) error {
	if len(args) == 0 {
		return startREPL()
	}

	if args[0] == "-c" {
		if len(args) < 2 {
			return fmt.Errorf("usage: roxie-cli -c \"<command>\"")
		}
		return runShellLine(args[1])
	}

	return runShellLine(strings.Join(args, " "))
}
