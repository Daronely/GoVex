package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// gitignoreLines match an entry that already ignores the generated `.gox/`
// tree, either bare or anchored to the repository root.
func goxIgnoredByLine(line string) bool {
	switch strings.TrimSpace(line) {
	case ".gox", ".gox/", "/.gox", "/.gox/":
		return true
	}
	return false
}

// ensureGoxIgnored makes sure the generated `.gox/` tree is gitignored, the
// way `govex init` scaffolds it. It creates `.gitignore` when the project has
// none, appends a `.gox/` line when an existing one lacks it, and reports
// whether the file was created or amended.
func ensureGoxIgnored(dir string) (bool, error) {
	path := filepath.Join(dir, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return false, err
		}
		if err := os.WriteFile(path, []byte(".gox/\n"), 0o644); err != nil {
			return false, err
		}
		return true, nil
	}
	for _, line := range strings.Split(string(data), "\n") {
		if goxIgnoredByLine(line) {
			return false, nil
		}
	}
	sep := ""
	if len(data) > 0 && data[len(data)-1] != '\n' {
		sep = "\n"
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return false, err
	}
	defer f.Close()
	if _, err := f.WriteString(sep + ".gox/\n"); err != nil {
		return false, err
	}
	return true, nil
}
