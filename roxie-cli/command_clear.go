package main

import "fmt"

func commandClear(_ []string) error {
	fmt.Print("\033[H\033[2J")
	return nil
}
