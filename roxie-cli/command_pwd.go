package main

import (
	"fmt"
	"os"
)

func commandPWD(_ []string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to read current directory: %w", err)
	}

	fmt.Println(cwd)
	return nil
}
