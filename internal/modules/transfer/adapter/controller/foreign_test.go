package controller

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"waylight/internal/modules/transfer/domain"
	"waylight/internal/modules/transfer/usecase"
)

type fakeImporter struct{}

func (fakeImporter) Import(context.Context, string, map[string][]byte, bool) (usecase.ImportOutcome, error) {
	return usecase.ImportOutcome{}, nil
}

func TestForeignImportLimitsUploads(t *testing.T) {
	for _, c := range []struct {
		format string
		size   int
		want   int
	}{
		{"homarr", domain.MaxConfigBytes + 1, http.StatusOK},
		{"homarr", domain.MaxBackupBytes + 1, http.StatusUnprocessableEntity},
		{"homepage", domain.MaxConfigBytes + 1, http.StatusUnprocessableEntity},
	} {
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		part, err := mw.CreateFormFile("file", "upload.zip")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(make([]byte, c.size))
		_ = mw.Close()
		req := httptest.NewRequest(http.MethodPost, "/api/transfer/import/"+c.format, &body)
		req.SetPathValue("format", c.format)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		rec := httptest.NewRecorder()
		NewForeignHandlers(fakeImporter{}).Import(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s with %d bytes: got %d, want %d", c.format, c.size, rec.Code, c.want)
		}
	}
}

type deadlineRecorder struct {
	*httptest.ResponseRecorder
	read, write time.Time
}

func (d *deadlineRecorder) SetReadDeadline(t time.Time) error  { d.read = t; return nil }
func (d *deadlineRecorder) SetWriteDeadline(t time.Time) error { d.write = t; return nil }

// A broken upload is not a large one, and the upload gets more time than the
// server allows other requests.
func TestForeignImportBrokenUpload(t *testing.T) {
	body := "--b\r\nContent-Disposition: form-data; name=\"file\"; filename=\"a.zip\"\r\n\r\ncut off"
	req := httptest.NewRequest(http.MethodPost, "/api/transfer/import/homarr", strings.NewReader(body))
	req.SetPathValue("format", "homarr")
	req.Header.Set("Content-Type", "multipart/form-data; boundary=b")
	rec := &deadlineRecorder{ResponseRecorder: httptest.NewRecorder()}
	start := time.Now()
	NewForeignHandlers(fakeImporter{}).Import(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if rec.read.Before(start.Add(uploadTimeout)) || rec.write.Before(start.Add(uploadTimeout)) {
		t.Fatalf("deadlines: %v %v", rec.read, rec.write)
	}
}
