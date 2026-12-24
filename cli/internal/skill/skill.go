// Package skill installs a skill into a workspace and hashes it.
package skill

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// notInstalled is what an agent does not get when it installs a skill: the tests and the bytecode.
var notInstalled = []string{"tests", "__pycache__"}

// walk calls visit for every file an agent would install from the skill folder, in path order,
// with its path relative to dir.
func walk(dir string, visit func(relative string, mode fs.FileMode) error) error {
	return filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if relative == "." {
			return nil
		}
		if slices.Contains(notInstalled, entry.Name()) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		return visit(relative, info.Mode())
	})
}

// Hash hashes the files an agent would install for the skill in dir, so an edit to the skill
// changes the hash. The tests are left out, since they are not part of the installed skill.
func Hash(dir string) (string, error) {
	digest := sha256.New()
	err := walk(dir, func(relative string, _ fs.FileMode) error {
		data, err := os.ReadFile(filepath.Join(dir, relative))
		if err != nil {
			return err
		}
		digest.Write([]byte(filepath.ToSlash(relative)))
		digest.Write([]byte{0})
		digest.Write(data)
		digest.Write([]byte{0})
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("hash the skill: %w", err)
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

// Install copies the skill in src to dst without its tests, as an agent would install it, and
// keeps file modes so scripts stay executable.
func Install(src, dst string) error {
	err := walk(src, func(relative string, mode fs.FileMode) error {
		data, err := os.ReadFile(filepath.Join(src, relative))
		if err != nil {
			return err
		}
		target := filepath.Join(dst, relative)
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			return err
		}
		return os.WriteFile(target, data, mode.Perm())
	})
	if err != nil {
		return fmt.Errorf("install the skill: %w", err)
	}
	return nil
}
