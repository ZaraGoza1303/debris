package uninstaller

import (
	"debris/types"
	"os"
	"os/exec"
	"strings"
)

func UninstallPacman(app types.Application) error {
	cmd := exec.Command("sudo", "pacman", "-Rns", app.Name)

	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func OwnedFilesPacman(app types.Application) ([]string, error) {
	cmd := exec.Command("pacman", "-Ql", app.Name)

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

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		// Format pacman -Ql: "package /path/to/file"
		files = append(files, fields[1])
	}

	return files, nil
}
