//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func openWithOS(path string) error {
	clean := filepath.Clean(path)
	if _, err := os.Stat(clean); err != nil {
		return fmt.Errorf("arquivo não encontrado: %w", err)
	}
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", clean).Start()
}

func openFolderWithOS(path string) error {
	clean := filepath.Clean(path)
	info, err := os.Stat(clean)
	if err == nil && !info.IsDir() {
		return exec.Command("explorer.exe", "/select,"+clean).Start()
	}
	dir := clean
	if err != nil {
		dir = filepath.Dir(clean)
	}
	if _, derr := os.Stat(dir); derr != nil {
		return fmt.Errorf("pasta não encontrada: %w", derr)
	}
	return exec.Command("explorer.exe", dir).Start()
}
