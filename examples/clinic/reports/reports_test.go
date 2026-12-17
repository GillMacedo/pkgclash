package reports

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMonthly(t *testing.T) {
	time.Sleep(400 * time.Millisecond) // simulates loading report templates
	// The same fixed directory that export's tests use.
	dir := filepath.Join("..", "export-work")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if _, err := Monthly(dir, "2026-12"); err != nil {
		t.Fatal(err)
	}
}
