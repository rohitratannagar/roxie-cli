package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func runCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: run <file-or-command> [args...]")
	}

	target := args[0]
	targetArgs := args[1:]

	info, statErr := os.Stat(target)
	switch {
	case statErr == nil:
		if info.IsDir() {
			return fmt.Errorf("cannot run directory: %s", target)
		}
		return runFileByLanguage(target, targetArgs, info.Mode())
	case errors.Is(statErr, os.ErrNotExist):
		return runInteractiveCommand(target, targetArgs)
	default:
		return fmt.Errorf("failed to access target %q: %w", target, statErr)
	}
}

func runFileByLanguage(path string, args []string, mode os.FileMode) error {
	ext := strings.ToLower(filepath.Ext(path))

	switch ext {
	case ".py":
		return runInteractiveCommand("python3", append([]string{path}, args...))
	case ".js":
		return runInteractiveCommand("node", append([]string{path}, args...))
	case ".ts":
		return runInteractiveCommand("ts-node", append([]string{path}, args...))
	case ".rb":
		return runInteractiveCommand("ruby", append([]string{path}, args...))
	case ".php":
		return runInteractiveCommand("php", append([]string{path}, args...))
	case ".pl":
		return runInteractiveCommand("perl", append([]string{path}, args...))
	case ".sh":
		return runInteractiveCommand("bash", append([]string{path}, args...))
	case ".go":
		return runInteractiveCommand("go", append([]string{"run", path}, args...))
	case ".java":
		// Java 11+ can run source files directly.
		return runInteractiveCommand("java", append([]string{path}, args...))
	case ".swift":
		return runInteractiveCommand("swift", append([]string{path}, args...))
	case ".c":
		return compileAndRun(path, "gcc", args)
	case ".cpp", ".cc", ".cxx":
		return compileAndRun(path, "g++", args)
	case ".rs":
		return compileAndRun(path, "rustc", args)
	}

	if mode&0o111 != 0 {
		return runInteractiveCommand(path, args)
	}

	return fmt.Errorf("unsupported file extension %q. run an explicit interpreter (example: run python3 %s) or make the file executable", ext, path)
}

func compileAndRun(sourcePath, compiler string, args []string) error {
	outPath, cleanup, err := tempBinaryPath()
	if err != nil {
		return err
	}
	defer cleanup()

	if err := runInteractiveCommand(compiler, []string{sourcePath, "-o", outPath}); err != nil {
		return err
	}

	return runInteractiveCommand(outPath, args)
}

func tempBinaryPath() (string, func(), error) {
	file, err := os.CreateTemp("", "roxie-cli-run-*")
	if err != nil {
		return "", nil, fmt.Errorf("failed to create temp file: %w", err)
	}

	path := file.Name()
	if err := file.Close(); err != nil {
		return "", nil, fmt.Errorf("failed to close temp file: %w", err)
	}
	if err := os.Remove(path); err != nil {
		return "", nil, fmt.Errorf("failed to prepare temp binary path: %w", err)
	}

	cleanup := func() {
		_ = os.Remove(path)
	}

	return path, cleanup, nil
}

func runInteractiveCommand(name string, args []string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("command failed (%s): %w", name, err)
	}

	return nil
}
