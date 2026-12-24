package outbox_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chetansinghsajwan/whetstone/cli/internal/apitest"
	"github.com/chetansinghsajwan/whetstone/cli/internal/outbox"
)

func TestSaveListLoadRemove(t *testing.T) {
	box := outbox.Outbox{Dir: filepath.Join(t.TempDir(), "outbox")}
	run := apitest.Run(time.Now())

	path, err := box.Save(run)
	if err != nil {
		t.Fatal(err)
	}
	paths, err := box.List()
	if err != nil || len(paths) != 1 || paths[0] != path {
		t.Fatalf("List = %v, %v, want [%s]", paths, err, path)
	}
	loaded, err := box.Load(path)
	if err != nil || loaded.Id != run.Id || len(loaded.CaseRuns) != 1 {
		t.Fatalf("Load = %+v, %v", loaded, err)
	}
	if err := box.Remove(path); err != nil {
		t.Fatal(err)
	}
	if paths, _ := box.List(); len(paths) != 0 {
		t.Fatalf("List after Remove = %v", paths)
	}
}

func TestSaveLeavesNoTemporaryFile(t *testing.T) {
	box := outbox.Outbox{Dir: t.TempDir()}

	if _, err := box.Save(apitest.Run(time.Now())); err != nil {
		t.Fatal(err)
	}

	entries, _ := os.ReadDir(box.Dir)
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			t.Fatalf("unexpected file %s", entry.Name())
		}
	}
}

func TestListOfAMissingFolderIsEmpty(t *testing.T) {
	box := outbox.Outbox{Dir: filepath.Join(t.TempDir(), "missing")}

	paths, err := box.List()

	if err != nil || len(paths) != 0 {
		t.Fatalf("List = %v, %v", paths, err)
	}
}
