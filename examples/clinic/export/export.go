// Package export writes CSV files into a working directory.
package export

import (
	"os"
	"path/filepath"
	"strings"
)

// WriteCSV writes rows to name in dir.
func WriteCSV(dir, name string, rows [][]string) error {
	var b strings.Builder
	for _, r := range rows {
		b.WriteString(strings.Join(r, ",") + "\n")
	}
	return os.WriteFile(filepath.Join(dir, name), []byte(b.String()), 0o644)
}
