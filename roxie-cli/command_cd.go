package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func commandCD(args []string) error {
	if len(args) > 1 {
		return fmt.Errorf("usage: cd [directory]")
	}

	target := ""
	if len(args) == 0 {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to resolve home directory: %w", err)
		}
		target = home
	} else {
		target = args[0]
	}

	absPath, err := filepath.Abs(target)
	if err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("cannot access directory %q: %w", absPath, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("not a directory: %s", absPath)
	}

	if err := os.Chdir(absPath); err != nil {
		return fmt.Errorf("failed to change directory: %w", err)
	}

	return nil
}
