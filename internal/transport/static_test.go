package transport

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/walterfan/lazy-rabbit-mmuc/internal/domain"
	"github.com/walterfan/lazy-rabbit-mmuc/internal/metrics"
)

func newStaticServer(t *testing.T, dir string) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	m := metrics.New()
	srv := NewServer(DefaultConfig(), domain.NewMemRegistry(nil), m, nil)
	srv.Routes(r)
	srv.ServeStatic(r, dir)
	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	return ts
}

func getStatus(t *testing.T, url string) (int, string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get %s: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	buf := make([]byte, 512)
	n, _ := resp.Body.Read(buf)
	return resp.StatusCode, string(buf[:n])
}

func TestServeStatic(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<title>app</title>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.js"), []byte("console.log(1)"), 0o600); err != nil {
		t.Fatal(err)
	}
	ts := newStaticServer(t, dir)

	// Index at root.
	if code, body := getStatus(t, ts.URL+"/"); code != http.StatusOK || body == "" {
		t.Fatalf("root = %d %q", code, body)
	}
	// Existing asset served directly.
	if code, _ := getStatus(t, ts.URL+"/app.js"); code != http.StatusOK {
		t.Fatalf("app.js = %d", code)
	}
	// SPA fallback for unknown route.
	if code, body := getStatus(t, ts.URL+"/room/1234"); code != http.StatusOK || body == "" {
		t.Fatalf("spa fallback = %d %q", code, body)
	}
	// API routes are not hijacked by the static fallback.
	if code, _ := getStatus(t, ts.URL+"/healthz"); code != http.StatusOK {
		t.Fatalf("healthz = %d", code)
	}
}
