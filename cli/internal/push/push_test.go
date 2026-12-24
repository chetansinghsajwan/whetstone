package push_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/chetansinghsajwan/whetstone/cli/internal/apitest"
	"github.com/chetansinghsajwan/whetstone/cli/internal/outbox"
	"github.com/chetansinghsajwan/whetstone/cli/internal/push"
)

// serverAnswering answers every request with status, except that it answers 401 to a request that
// lacks the bearer token the tests use.
func serverAnswering(status int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.WriteHeader(status)
	}))
}

func boxWithARun(t *testing.T) outbox.Outbox {
	t.Helper()
	box := outbox.Outbox{Dir: t.TempDir()}
	if _, err := box.Save(apitest.Run(time.Now())); err != nil {
		t.Fatal(err)
	}
	return box
}

func TestPushUploadsAndRemovesTheRun(t *testing.T) {
	server := serverAnswering(http.StatusCreated)
	defer server.Close()
	box := boxWithARun(t)

	result, err := push.Run(context.Background(), box, server.URL, "secret-token")

	if err != nil || result.Uploaded != 1 || result.Known != 0 {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
	if paths, _ := box.List(); len(paths) != 0 {
		t.Fatalf("the outbox still holds %v", paths)
	}
}

func TestPushCountsARunTheServerAlreadyHad(t *testing.T) {
	server := serverAnswering(http.StatusOK)
	defer server.Close()

	result, err := push.Run(context.Background(), boxWithARun(t), server.URL, "secret-token")

	if err != nil || result.Uploaded != 0 || result.Known != 1 {
		t.Fatalf("result = %+v, err = %v", result, err)
	}
}

func TestPushKeepsTheRunWhenTheServerRefuses(t *testing.T) {
	server := serverAnswering(http.StatusBadRequest)
	defer server.Close()
	box := boxWithARun(t)

	if _, err := push.Run(context.Background(), box, server.URL, "secret-token"); err == nil {
		t.Fatal("want an error")
	}
	if paths, _ := box.List(); len(paths) != 1 {
		t.Fatalf("the outbox holds %v, want the run kept", paths)
	}
}

func TestPushKeepsTheRunWhenTheServerIsDown(t *testing.T) {
	server := serverAnswering(http.StatusCreated)
	url := server.URL
	server.Close()
	box := boxWithARun(t)

	if _, err := push.Run(context.Background(), box, url, "secret-token"); err == nil {
		t.Fatal("want an error")
	}
	if paths, _ := box.List(); len(paths) != 1 {
		t.Fatalf("the outbox holds %v, want the run kept", paths)
	}
}

func TestPushKeepsTheRunAndNamesTheTokenWhenTheServerRefusesIt(t *testing.T) {
	server := serverAnswering(http.StatusCreated)
	defer server.Close()
	box := boxWithARun(t)

	_, err := push.Run(context.Background(), box, server.URL, "wrong")

	if err == nil || !strings.Contains(err.Error(), "WHETSTONE_TOKEN") {
		t.Fatalf("err = %v, want one naming WHETSTONE_TOKEN", err)
	}
	if paths, _ := box.List(); len(paths) != 1 {
		t.Fatalf("the outbox holds %v, want the run kept", paths)
	}
}
