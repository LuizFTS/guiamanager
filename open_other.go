//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func openWithOS(path string) error {
	clean := filepath.Clean(path)
	if _, err := os.Stat(clean); err != nil {
		return fmt.Errorf("arquivo não encontrado: %w", err)
	}
	cmd := "xdg-open"
	if runtime.GOOS == "darwin" {
		cmd = "open"
	}
	return exec.Command(cmd, clean).Start()
}

func openFolderWithOS(path string) error {
	clean := filepath.Clean(path)
	info, err := os.Stat(clean)
	dir := clean
	if err != nil || !info.IsDir() {
		dir = filepath.Dir(clean)
	}
	return openWithOS(dir)
}
