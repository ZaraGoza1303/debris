package uninstaller

import (
	"debris/types"
	"os"
	"os/exec"
	"strings"
)

func UninstallApt(app types.Application) error {
	cmd := exec.Command("sudo", "apt", "purge", "-y", app.Name)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func OwnedFilesApt(app types.Application) ([]string, error) {
	cmd := exec.Command("dpkg", "-L", app.Name)

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var files []string
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		files = append(files, line)
	}

	return files, nil
}
