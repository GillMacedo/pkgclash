// Package patients looks up patients through a records API.
package patients

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// Name fetches a patient's name from the records API at url.
func Name(url, id string) (string, error) {
	resp, err := http.Get(url + "/patients/" + id)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}

// Save writes a patient's name to a file in dir.
func Save(dir, id, name string) error {
	return os.WriteFile(filepath.Join(dir, id+".txt"), []byte(name), 0o644)
}
