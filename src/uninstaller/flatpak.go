package uninstaller

import (
	"debris/types"
	"os"
	"os/exec"
	"path/filepath"
)

func UninstallFlatpak(app types.Application) error {
	target := app.Name
	if app.ID != "" {
		target = app.ID
	}

	cmd := exec.Command("flatpak", "uninstall", "--delete-data", target)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func OwnedFilesFlatpak(app types.Application) ([]string, error) {
	target := app.Name
	if app.ID != "" {
		target = app.ID
	}

	homeDir, _ := os.UserHomeDir()

	dirs := []string{
		"/var/lib/flatpak/app/" + target,
		filepath.Join(homeDir, ".var", "app", target),
	}

	return dirs, nil
}
