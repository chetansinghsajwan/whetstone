package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/uuid"

	"github.com/chetansinghsajwan/whetstone/backend/internal/api"
	"github.com/chetansinghsajwan/whetstone/backend/internal/apitest"
	"github.com/chetansinghsajwan/whetstone/backend/internal/server"
)

// memoryStore keeps runs in a map, in place of Postgres.
type memoryStore struct {
	runs map[uuid.UUID]api.Run
}

func (m *memoryStore) CreateRun(_ context.Context, run api.Run) (bool, error) {
	if _, found := m.runs[run.Id]; found {
		return false, nil
	}
	m.runs[run.Id] = run
	return true, nil
}

func (m *memoryStore) ListRuns(_ context.Context) ([]api.RunSummary, error) {
	summaries := []api.RunSummary{}
	for _, run := range m.runs {
		summaries = append(summaries, api.RunSummary{Id: run.Id, Model: run.Model, CaseRunCount: int32(len(run.CaseRuns))})
	}
	return summaries, nil
}

func newServer() (http.Handler, *memoryStore) {
	store := &memoryStore{runs: map[uuid.UUID]api.Run{}}
	assets := fstest.MapFS{"index.html": {Data: []byte("<h1>page</h1>")}}
	return server.New(store, assets), store
}

func post(handler http.Handler, run api.Run) *httptest.ResponseRecorder {
	body, _ := json.Marshal(run)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/runs", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestCreatingARunTwiceStoresItOnce(t *testing.T) {
	handler, store := newServer()
	run := apitest.Run(time.Now())

	first := post(handler, run)
	second := post(handler, run)

	if first.Code != http.StatusCreated || second.Code != http.StatusOK || len(store.runs) != 1 {
		t.Fatalf("codes = %d, %d, stored = %d, want 201, 200, 1", first.Code, second.Code, len(store.runs))
	}
}

func TestAnInvalidRunIsRejected(t *testing.T) {
	handler, store := newServer()
	run := apitest.Run(time.Now())
	run.Repeats = 0

	response := post(handler, run)

	if response.Code != http.StatusBadRequest || len(store.runs) != 0 {
		t.Fatalf("code = %d, stored = %d, want 400, 0", response.Code, len(store.runs))
	}
}

func TestListingReturnsTheRuns(t *testing.T) {
	handler, _ := newServer()
	post(handler, apitest.Run(time.Now()))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/runs", http.NoBody))

	var summaries []api.RunSummary
	if err := json.Unmarshal(recorder.Body.Bytes(), &summaries); err != nil || len(summaries) != 1 {
		t.Fatalf("body = %s, err = %v", recorder.Body.String(), err)
	}
}

func TestThePageIsServedAtTheRoot(t *testing.T) {
	handler, _ := newServer()

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", http.NoBody))

	if recorder.Code != http.StatusOK || recorder.Body.String() != "<h1>page</h1>" {
		t.Fatalf("code = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}
