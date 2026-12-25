package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCoverUsesConfiguredProxy(t *testing.T) {
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = io.WriteString(w, "fake cover")
	}))
	defer target.Close()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodConnect || r.Host != strings.TrimPrefix(target.URL, "https://") {
			t.Error("unexpected proxy request")
		}
		http.Error(w, "proxy reached", http.StatusBadGateway)
	}))
	defer proxy.Close()
	oldAssetClient := trackAssetClient
	oldClient := httpClient
	oldTLS := mTLSConfig
	mTLSConfig = &tls.Config{}
	t.Cleanup(func() { trackAssetClient, httpClient, mTLSConfig = oldAssetClient, oldClient, oldTLS })
	SetupClient(proxy.URL, nil)
	cover := &Track{CoverUri: strings.TrimPrefix(target.URL, "https://") + "/%%"}
	var output bytes.Buffer
	if _, err := DownloadTrackCover(&output, cover, 200); err == nil || !strings.Contains(err.Error(), "Bad Gateway") {
		t.Fatalf("expected the proxy's error, got %v", err)
	}
}

func TestTrackReadTimerStartsAtFirstRead(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	reader := NewTimeLimitedReader(io.NopCloser(strings.NewReader("test data")), ctx, cancel, 20*time.Millisecond)
	defer reader.Close()
	select {
	case <-ctx.Done():
		t.Fatal("reader canceled before playback read the body")
	case <-time.After(100 * time.Millisecond):
	}
	if n, err := reader.Read(make([]byte, 4)); n != 4 || err != nil {
		t.Fatalf("read = %d, %v", n, err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("timer failed to cancel")
	}
}
