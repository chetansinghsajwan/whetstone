// Package git reads which commit a repo is at.
package git

import (
	"os/exec"
	"strings"
)

// State returns the commit the repo at root is at and whether tracked files have uncommitted
// changes. When git cannot say it returns "unknown" and true.
func State(root string) (commit string, dirty bool) {
	head := exec.Command("git", "rev-parse", "HEAD")
	head.Dir = root
	out, err := head.Output()
	if err != nil {
		return "unknown", true
	}
	status := exec.Command("git", "status", "--porcelain", "--untracked-files=no")
	status.Dir = root
	changes, err := status.Output()
	if err != nil {
		return "unknown", true
	}
	return strings.TrimSpace(string(out)), strings.TrimSpace(string(changes)) != ""
}
