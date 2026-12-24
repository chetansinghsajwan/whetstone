// Package outbox keeps runs on disk until they are uploaded, so a run is never lost when the
// server is down.
package outbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chetansinghsajwan/whetstone/cli/internal/api"
)

// Outbox is a folder with one JSON file per run that has not been uploaded.
type Outbox struct {
	Dir string
}

// DefaultDir returns the folder under the user's state directory, which is not part of any repo.
func DefaultDir() (string, error) {
	state := os.Getenv("XDG_STATE_HOME")
	if state == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find the home directory: %w", err)
		}
		state = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(state, "whetstone", "outbox"), nil
}

// Save writes a run to the outbox and returns the file. The file appears whole or not at all.
func (o Outbox) Save(run api.Run) (string, error) {
	if err := os.MkdirAll(o.Dir, 0o700); err != nil {
		return "", fmt.Errorf("create the outbox: %w", err)
	}
	data, err := json.MarshalIndent(run, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode the run: %w", err)
	}
	path := filepath.Join(o.Dir, run.Id.String()+".json")
	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, 0o600); err != nil {
		return "", fmt.Errorf("write the run: %w", err)
	}
	if err := os.Rename(temp, path); err != nil {
		return "", fmt.Errorf("move the run into place: %w", err)
	}
	return path, nil
}

// List returns the files of the runs waiting to be uploaded, oldest name first.
func (o Outbox) List() ([]string, error) {
	entries, err := os.ReadDir(o.Dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the outbox: %w", err)
	}
	var paths []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			paths = append(paths, filepath.Join(o.Dir, entry.Name()))
		}
	}
	return paths, nil
}

// Load reads one run file.
func (o Outbox) Load(path string) (api.Run, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return api.Run{}, fmt.Errorf("read the run: %w", err)
	}
	var run api.Run
	if err := json.Unmarshal(data, &run); err != nil {
		return api.Run{}, fmt.Errorf("decode %s: %w", path, err)
	}
	return run, nil
}

// Remove deletes an uploaded run.
func (o Outbox) Remove(path string) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("remove the run: %w", err)
	}
	return nil
}
