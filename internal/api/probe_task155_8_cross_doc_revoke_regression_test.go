package api_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"task155-archverify/internal/api"
	"task155-archverify/internal/service"
	"task155-archverify/internal/store"
)

func TestBug08_CrossDocumentVersionRevokeIsRejected(t *testing.T) {
	s, err := store.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	svc := service.NewService(s)
	a, err := svc.SubmitDocument(service.SubmitInput{Content: "alpha"}, "probe")
	if err != nil {
		t.Fatal(err)
	}
	b, err := svc.SubmitDocument(service.SubmitInput{Content: "bravo"}, "probe")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Publish(a.Doc.ID, "probe"); err != nil {
		t.Fatal(err)
	}
	pb, err := svc.Publish(b.Doc.ID, "probe")
	if err != nil {
		t.Fatal(err)
	}
	h := api.New(svc).Handler()
	req := httptest.NewRequest(http.MethodPost, "/api/documents/"+a.Doc.ID+"/versions/"+pb.ID+"/revoke", bytes.NewReader([]byte("{}")))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code < 400 || rec.Code >= 500 {
		t.Fatalf("cross-document revoke status=%d body=%s", rec.Code, rec.Body.String())
	}
	got, err := s.GetPublishVersion(pb.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "active" {
		t.Fatalf("cross-document revoke changed version: %s", got.Status)
	}
}
