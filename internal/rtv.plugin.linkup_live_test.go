//go:build linkuplive

package internal

// Live LinkUp probe — NOT part of `make ci`. Run by hand with a real key:
//
//	RETRIEVR_LINKUP_API_KEY=... go test -tags linkuplive -run TestLinkupLive -v ./internal/
//
// It exercises the plugin's own request/decode path AND the full Router
// (the path an embedding caller such as AIgentFlow takes), and writes the raw
// response body to $LINKUP_LIVE_RECORD (when set) so a redacted fixture can be
// cut from a real answer. It never prints the key.

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"
)

type recordingTransport struct {
	base http.RoundTripper
	body []byte
	code int
}

func (t *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	b, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	t.body, t.code = b, resp.StatusCode
	resp.Body = io.NopCloser(bytes.NewReader(b))
	return resp, nil
}

func TestLinkupLive(t *testing.T) {
	key := os.Getenv("RETRIEVR_LINKUP_API_KEY")
	if key == "" {
		t.Skip("RETRIEVR_LINKUP_API_KEY unset")
	}
	ctx := context.Background()

	p := &LinkupPlugin{}
	if err := p.Initialize(ctx, PluginConfig{Enabled: true, APIKey: key, Timeout: Duration{Duration: 20 * time.Second}}); err != nil {
		t.Fatal(err)
	}
	rec := &recordingTransport{base: p.httpClient.Transport}
	p.httpClient.Transport = rec

	res, err := p.Search(ctx, SearchParams{Query: "GDPR", Limit: 0})
	t.Logf("plugin: http=%d bytes=%d err=%v", rec.code, len(rec.body), err)
	if res != nil {
		t.Logf("plugin: %d results", len(res.Results))
	}
	if path := os.Getenv("LINKUP_LIVE_RECORD"); path != "" {
		_ = os.WriteFile(path, rec.body, 0o600)
	}

	// Full router, the embedding path, with the deployed AIF config shape.
	plugins := map[string]SourcePlugin{SourceLinkup: p}
	rl := NewSourceRateLimitManager(DefaultCredentialBucketTTL)
	rl.Register(RateLimiterConfig{SourceID: SourceLinkup, RequestsPerSecond: 5, Burst: 5})
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelDebug}))
	r := NewRouter(RouterConfig{DefaultSources: []string{SourceLinkup}, DedupEnabled: true, PerSourceTimeout: Duration{Duration: 20 * time.Second}},
		plugins, map[string]string{SourceLinkup: key}, nil,
		rl, &CredentialResolver{}, NewMetrics(), logger)
	for _, limit := range []int{0, 10} {
		merged, err := r.Search(ctx, SearchParams{Query: "GDPR", Limit: limit}, nil, nil)
		if err != nil {
			t.Logf("router limit=%d: err=%v", limit, err)
			continue
		}
		t.Logf("router limit=%d: total=%d queried=%v failed=%v hasMore=%v",
			limit, merged.TotalResults, merged.SourcesQueried, merged.SourcesFailed, merged.HasMore)
	}
}
