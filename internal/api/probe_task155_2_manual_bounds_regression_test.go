package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task155-archverify/internal/service"
	"task155-archverify/internal/store"
)

func TestBug02_ManualMarkBoundsAreRejected(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	h := New(service.NewService(s)).Handler()
	body, _ := json.Marshal(map[string]any{"title": "bad", "content": "abc", "marks": []map[string]any{{"start": 99, "end": 100, "category": "manual"}}})
	req := httptest.NewRequest(http.MethodPost, "/api/documents", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("invalid mark panicked: %v", r)
			}
		}()
		h.ServeHTTP(rec, req)
	}()
	if rec.Code < 400 || rec.Code >= 500 {
		t.Fatalf("invalid mark status=%d body=%s", rec.Code, rec.Body.String())
	}
	stats, err := s.Stats()
	if err != nil {
		t.Fatal(err)
	}
	if stats.Documents != 0 {
		t.Fatalf("invalid mark persisted a document: %+v", stats)
	}
}
