package patients

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// These tests use a free port from httptest and a directory from t.TempDir,
// so they can run next to any other package.
func TestName(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Ada"))
	}))
	defer srv.Close()
	time.Sleep(300 * time.Millisecond)
	got, err := Name(srv.URL, "p-1")
	if err != nil || got != "Ada" {
		t.Fatalf("Name = %q, %v; want Ada", got, err)
	}
}

func TestSave(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, "p-1", "Ada"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "p-1.txt")); string(b) != "Ada" {
		t.Fatalf("file has %q", b)
	}
}
