// Package reports builds monthly report files.
package reports

import (
	"os"
	"path/filepath"
)

// Monthly writes a report for month into dir.
func Monthly(dir, month string) (string, error) {
	path := filepath.Join(dir, "report-"+month+".txt")
	return path, os.WriteFile(path, []byte("visits: 0\n"), 0o644)
}
