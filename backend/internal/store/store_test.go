package store_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chetansinghsajwan/whetstone/backend/internal/apitest"
	"github.com/chetansinghsajwan/whetstone/backend/internal/store"
)

// openTestStore opens the database in WHETSTONE_DATABASE_URL, or the local one that
// `task start-database` runs, and skips the test when neither is up.
func openTestStore(t *testing.T) *store.Store {
	t.Helper()
	url := os.Getenv("WHETSTONE_DATABASE_URL")
	if url == "" {
		socket, err := filepath.Abs(filepath.Join("..", "..", "..", ".tmp", "postgres", "sock"))
		if err != nil {
			t.Fatal(err)
		}
		url = "postgresql://whetstone@/whetstone?host=" + socket
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	db, err := store.Open(ctx, url)
	if err != nil {
		t.Skipf("no Postgres is running, start one with `task start-database`: %v", err)
	}
	t.Cleanup(db.Close)
	return db
}

func TestARunIsStoredOnceAndListed(t *testing.T) {
	db := openTestStore(t)
	ctx := context.Background()
	run := apitest.Run(time.Now().UTC().Truncate(time.Microsecond))

	first, err := db.CreateRun(ctx, run)
	if err != nil || !first {
		t.Fatalf("first CreateRun = %v, %v, want true", first, err)
	}
	second, err := db.CreateRun(ctx, run)
	if err != nil || second {
		t.Fatalf("second CreateRun = %v, %v, want false", second, err)
	}

	summaries, err := db.ListRuns(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, summary := range summaries {
		if summary.Id == run.Id {
			if summary.CaseRunCount != 1 || summary.PassedCount != 1 || summary.CostUsd != 0.01 {
				t.Fatalf("summary = %+v", summary)
			}
			return
		}
	}
	t.Fatalf("run %s is not in the list", run.Id)
}
