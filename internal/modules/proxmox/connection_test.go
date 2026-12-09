package proxmox

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"waylight/internal/modules/proxmox/adapter/gateway"
	"waylight/internal/platform/httpclient"
)

func TestCheckNamesAMismatchingFingerprint(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	pinned := func(fp string) *http.Client { return httpclient.New(httpclient.WithPinnedCertificate(fp)) }
	check := connectionSpecs(gateway.NewAPI(http.DefaultClient, pinned))[0].Check
	err := check(context.Background(), srv.URL, map[string]string{"tokenId": "monitor@pve!waylight", "secret": "s",
		"fingerprint": strings.Repeat("ab", 32)})
	if err == nil || !strings.Contains(err.Error(), "does not match the fingerprint") {
		t.Fatalf("%v", err)
	}
}
