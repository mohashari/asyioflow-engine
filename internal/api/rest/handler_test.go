package rest_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/mohashari/asyioflow-engine/internal/api/rest"
	"github.com/mohashari/asyioflow-engine/internal/engine"
	"github.com/mohashari/asyioflow-engine/internal/queue"
	"github.com/mohashari/asyioflow-engine/internal/store"
	"github.com/mohashari/asyioflow-engine/tests/testutil"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	rc := testutil.StartRedis(t)
	pg := testutil.StartPostgres(t)
	db, err := sqlx.Connect("postgres", pg.DSN)
	if err != nil {
		t.Fatalf("connect db: %v", err)
	}
	migrations, err := os.ReadFile("../../../migrations/001_create_jobs.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	db.MustExec(string(migrations))
	t.Cleanup(func() { db.Close() })
	rdb := redis.NewClient(&redis.Options{Addr: rc.Addr})
	t.Cleanup(func() { rdb.Close() })
	e := engine.New(queue.NewRedisQueue(rc.Addr), store.NewPostgresStore(db), rdb)
	return rest.NewRouter(e, rdb)
}

func TestPOST_Jobs_SubmitsJobAndReturns201(t *testing.T) {
	srv := newTestServer(t)

	body, _ := json.Marshal(map[string]any{
		"type":    "send-email",
		"payload": map[string]any{"to": "a@b.com"},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jobs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d — body: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]any
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["id"] == "" || resp["id"] == nil {
		t.Error("expected non-empty job ID in response")
	}
}

func TestGET_Jobs_ID_ReturnsJob(t *testing.T) {
	srv := newTestServer(t)

	body, _ := json.Marshal(map[string]any{"type": "process"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jobs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var created map[string]any
	json.NewDecoder(rec.Body).Decode(&created)
	id := created["id"].(string)

	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/"+id, nil)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec2.Code)
	}
}

func TestPOST_Jobs_MissingType_Returns400(t *testing.T) {
	srv := newTestServer(t)

	body, _ := json.Marshal(map[string]any{"payload": map[string]any{}})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jobs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestDELETE_Jobs_ID_CancelsJob(t *testing.T) {
	srv := newTestServer(t)

	body, _ := json.Marshal(map[string]any{"type": "cancel-me"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jobs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	var created map[string]any
	json.NewDecoder(rec.Body).Decode(&created)
	id := created["id"].(string)

	req2 := httptest.NewRequest(http.MethodDelete, "/api/v1/jobs/"+id, nil)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", rec2.Code)
	}
}

func TestStreamJobs_SendsEvent(t *testing.T) {
	if os.Getenv("INTEGRATION") == "" {
		t.Skip("set INTEGRATION=1 to run")
	}
	srv := newTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/stream", nil)
	ctx, cancel := context.WithTimeout(req.Context(), 3*time.Second)
	defer cancel()
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		srv.ServeHTTP(w, req)
		close(done)
	}()

	time.Sleep(100 * time.Millisecond)
	body := `{"type":"sse-test"}`
	submitReq := httptest.NewRequest(http.MethodPost, "/api/v1/jobs", bytes.NewBufferString(body))
	submitReq.Header.Set("Content-Type", "application/json")
	submitW := httptest.NewRecorder()
	srv.ServeHTTP(submitW, submitReq)
	require.Equal(t, http.StatusCreated, submitW.Code)

	<-done
	require.Contains(t, w.Body.String(), "data:")
}

func TestListJobs(t *testing.T) {
	if os.Getenv("INTEGRATION") == "" {
		t.Skip("set INTEGRATION=1 to run")
	}
	srv := newTestServer(t)

	// Submit two jobs first
	body1 := `{"type":"test-job-1"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/jobs", bytes.NewBufferString(body1))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	srv.ServeHTTP(w1, req1)
	require.Equal(t, http.StatusCreated, w1.Code)

	body2 := `{"type":"test-job-2"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/jobs", bytes.NewBufferString(body2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	srv.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusCreated, w2.Code)

	// List jobs
	req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs", nil)
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var jobs []map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &jobs))
	require.GreaterOrEqual(t, len(jobs), 2)
}
