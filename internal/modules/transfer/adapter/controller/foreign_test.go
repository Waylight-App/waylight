package controller

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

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
