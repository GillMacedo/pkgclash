package export

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// workDir is a fixed directory next to the package, shared by every run.
var workDir = filepath.Join("..", "export-work")

func TestWriteCSV(t *testing.T) {
	if err := os.Mkdir(workDir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(workDir)
	for i := 0; i < 10; i++ {
		if err := WriteCSV(workDir, "visits.csv", [][]string{{"p-1", "2026-12-01"}}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond) // simulates a large export
	}
}
