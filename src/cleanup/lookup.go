package cleanup

import (
	"debris/types"
	"debris/utils"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

type Residual struct {
	Path     string
	Category string
	IsDir    bool
}

func Lookup(app types.Application, config types.Config, ownedFiles []string) ([]Residual, error) {
	roots := lookupRoots(app, config)
	excludes := expandExcludes(config)

	targets := []string{app.Name}
	if app.Source == "flatpak" && app.ID != "" {
		targets = append(targets, app.ID)
	}

	// Only filter by ownership when the package owns paths inside a scanned root.
	checkOwnership := len(ownedFiles) > 0 && ownershipInRoots(ownedFiles, roots)

	var results []Residual
	seen := make(map[string]bool)

	for _, root := range roots {
		if isExcluded(root.Path, excludes) {
			continue
		}

		// Only check direct children; deeper entries usually belong to other apps.
		entries, err := os.ReadDir(root.Path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrPermission) {
				continue
			}
			return nil, err
		}

		for _, entry := range entries {
			path := filepath.Join(root.Path, entry.Name())

			if isExcluded(path, excludes) {
				continue
			}

			// Do not follow symlinks.
			if entry.Type()&os.ModeSymlink != 0 {
				continue
			}

			if !matchesAny(entry.Name(), targets) {
				continue
			}

			// Require the match to be under an owned path.
			if checkOwnership && !isOwned(path, ownedFiles) {
				continue
			}

			if seen[path] {
				continue
			}
			seen[path] = true

			results = append(results, Residual{
				Path:     path,
				Category: root.Category,
				IsDir:    entry.IsDir(),
			})
		}
	}

	return results, nil
}

// isOwned reports whether path is under any owned path.
func isOwned(path string, ownedFiles []string) bool {
	for _, owned := range ownedFiles {
		if owned == "" {
			continue
		}
		if path == owned || strings.HasPrefix(path, owned+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

// ownershipInRoots reports whether any owned path is inside a root.
func ownershipInRoots(ownedFiles []string, roots []types.SearchRoot) bool {
	for _, owned := range ownedFiles {
		if owned == "" {
			continue
		}
		for _, root := range roots {
			if owned == root.Path || strings.HasPrefix(owned, root.Path+string(os.PathSeparator)) {
				return true
			}
		}
	}
	return false
}

func lookupRoots(app types.Application, config types.Config) []types.SearchRoot {
	paths := make([]types.SearchRoot, 0, len(config.Lookup.Paths))

	for _, path := range config.Lookup.Paths {
		paths = append(paths, path)
	}

	switch app.Source {
	case "flatpak":
		paths = append(paths, config.Lookup.Flatpak.Paths...)

	case "AppImage":
		paths = append(paths, config.Lookup.AppImage.Paths...)
	}

	seen := make(map[string]bool, len(paths))
	roots := make([]types.SearchRoot, 0, len(paths))

	for _, path := range paths {
		expanded := utils.ExpandHome(path.Path)
		if expanded == "" || seen[expanded] {
			continue
		}

		seen[expanded] = true
		roots = append(roots, types.SearchRoot{
			Path:     expanded,
			Category: path.Category,
		})
	}

	return roots
}

func normalize(name string) string {
	return strings.Map(func(r rune) rune {
		// Cek apakah unicode termasuk letter dan digit, kalau iya maka buat lowercase
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
}

func matchesAny(entry string, targets []string) bool {
	for _, target := range targets {
		if matches(entry, target) {
			return true
		}
	}

	return false
}

func matches(entry string, targetApp string) bool {
	normalized := normalize(entry)

	// Ambil nama file/folder tanpa extension
	withoutExt := normalize(strings.TrimSuffix(
		entry,
		filepath.Ext(entry),
	))

	target := normalize(targetApp)

	if normalized == target || withoutExt == target {
		return true
	}

	return false
}

// expandExcludes mengembalikan daftar jalur exclude yang sudah diperluas (~ dan $HOME).
func expandExcludes(config types.Config) []string {
	var result []string
	for _, p := range config.Lookup.Exclude {
		expanded := utils.ExpandHome(p)
		if expanded != "" {
			result = append(result, expanded)
		}
	}
	return result
}

// isExcluded mengembalikan true jika path berada di dalam salah satu jalur exclude.
func isExcluded(path string, excludes []string) bool {
	for _, excl := range excludes {
		if excl == "" {
			continue
		}
		if path == excl || strings.HasPrefix(path, excl+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}
