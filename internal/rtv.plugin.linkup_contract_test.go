package internal

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// v2.30.1 — LinkUp contract tests against a RECORDED REAL answer.
//
// itsatony/retrievr-mcp#8: every embedded search through LinkUp came back with
// 0 results while LinkUp itself answered 20. The plugin's own tests only ever
// fed it a response the test had built, so nothing compared the plugin, or the
// router behind it, with what LinkUp actually sends. The fixture below is cut
// from a live POST /v1/search (outputType=searchResults, q="GDPR") on
// 2026-11-29: the first eight rows, `content` shortened, every key kept.
// ---------------------------------------------------------------------------

const linkupRecordedFixture = "testdata/linkup_search_searchResults_2026-11-29.json"

func linkupRecordedServer(t *testing.T) (*httptest.Server, int) {
	t.Helper()
	raw, err := os.ReadFile(linkupRecordedFixture)
	require.NoError(t, err)
	var shape struct {
		Results []map[string]any `json:"results"`
	}
	require.NoError(t, json.Unmarshal(raw, &shape))
	require.NotEmpty(t, shape.Results)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body linkupSearchRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Q == "" || r.URL.Path != linkupSearchPath {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	t.Cleanup(srv.Close)
	return srv, len(shape.Results)
}

func TestLinkup_Contract_RecordedAnswerMapsEveryRow(t *testing.T) {
	t.Parallel()
	srv, n := linkupRecordedServer(t)
	p := newLinkupTestPlugin(t, srv.URL, linkupTestServerKey)

	got, err := p.Search(context.Background(), SearchParams{Query: "GDPR"})
	require.NoError(t, err)
	require.Len(t, got.Results, n, "every recorded text row must map")

	first := got.Results[0]
	assert.Equal(t, "https://gdpr.eu/what-is-gdpr/", first.URL)
	assert.Contains(t, first.Title, "GDPR", "name → Title")
	assert.NotEmpty(t, first.Abstract, "content → Abstract")
	assert.Equal(t, "2018-11-07", first.Published, "publishedAt → Published")
	for _, pub := range got.Results {
		assert.NotEmpty(t, pub.Title)
		assert.NotEmpty(t, pub.URL)
		assert.Equal(t, SourceLinkup, pub.Source)
	}
}

// THE REGRESSION: an embedding caller (AIgentFlow's search://retrievr step)
// passes Limit 0 when its step names no limit. Before v2.30.1 the router's
// truncation turned that into allResults[:0] — an empty success with HasMore.
func TestLinkup_Contract_RouterWithUnsetLimitReturnsTheRecordedRows(t *testing.T) {
	t.Parallel()
	srv, n := linkupRecordedServer(t)
	plugins := map[string]SourcePlugin{SourceLinkup: newLinkupTestPlugin(t, srv.URL, linkupTestServerKey)}
	r := newTestRouterWithPlugins(t, plugins)

	merged, err := r.Search(context.Background(), SearchParams{Query: "GDPR"}, nil, nil)
	require.NoError(t, err)
	assert.Equal(t, []string{SourceLinkup}, merged.SourcesQueried)
	assert.Empty(t, merged.SourcesFailed)
	want := min(n, DefaultSearchLimit)
	assert.Len(t, merged.Results, want, "an unset limit is the default limit, never zero")
	assert.Equal(t, want, merged.TotalResults)
}

func TestLinkup_Search_AcceptsRowsWithNoType(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"results":[{"name":"A","url":"https://a.example","content":"a"},{"type":"text","name":"B","url":"https://b.example","content":"b"},{"type":"image","name":"C","url":"https://c.example/c.png"}]}`)
	}))
	defer srv.Close()
	p := newLinkupTestPlugin(t, srv.URL, linkupTestServerKey)

	got, err := p.Search(context.Background(), SearchParams{Query: "q", Limit: 10})
	require.NoError(t, err)
	require.Len(t, got.Results, 2, "absent type and type=text are consumed; image is not")
	assert.Equal(t, "A", got.Results[0].Title)
	assert.Equal(t, "B", got.Results[1].Title)
}

// N>0 rows in, 0 mapped: an empty success, but a LOUD one.
//
// Not parallel: it swaps slog's process default to read the plugin's WARN.
func TestLinkup_Search_WarnsWhenEveryRowIsDropped(t *testing.T) {
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"results":[{"type":"image","name":"C","url":"https://c.example/c.png"}]}`)
	}))
	defer srv.Close()
	p := newLinkupTestPlugin(t, srv.URL, linkupTestServerKey)

	got, err := p.Search(context.Background(), SearchParams{Query: "q", Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, got.Results)
	assert.Contains(t, buf.String(), linkupLogMsgAllRowsDropped)
	assert.Contains(t, buf.String(), `"upstream_result_count":1`)
}

func TestLinkup_Search_UpstreamErrorsAreErrorsNeverEmptyResults(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		status int
		body   string
		is     error
	}{
		"401":        {http.StatusUnauthorized, `{}`, ErrCredentialInvalid},
		"403":        {http.StatusForbidden, `{}`, ErrCredentialInvalid},
		"429":        {http.StatusTooManyRequests, `{}`, ErrRateLimitExceeded},
		"500":        {http.StatusInternalServerError, `oops`, nil},
		"bad json":   {http.StatusOK, `{"results":[`, nil},
		"non-object": {http.StatusOK, `"nope"`, nil},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()
			p := newLinkupTestPlugin(t, srv.URL, linkupTestServerKey)
			got, err := p.Search(context.Background(), SearchParams{Query: "q", Limit: 10})
			require.Error(t, err)
			assert.Nil(t, got)
			if tc.is != nil {
				assert.ErrorIs(t, err, tc.is)
			}
		})
	}
}

// The router's own N>0-in / 0-out WARN: rows that the merge steps drop must
// not read as "nothing found" in the logs.
func TestRouter_WarnsWhenSourcesAnsweredButNoRowSurvived(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"results":[{"type":"text","name":"Old","url":"https://old.example","content":"x","publishedAt":"2001-01-01"}]}`)
	}))
	defer srv.Close()
	plugins := map[string]SourcePlugin{SourceLinkup: newLinkupTestPlugin(t, srv.URL, linkupTestServerKey)}
	var buf bytes.Buffer
	cfg := testRouterConfig()
	cfg.DefaultSources = []string{SourceLinkup}
	r := NewRouter(cfg, plugins, nil, nil, testRateLimits(plugins), &CredentialResolver{}, nil,
		slog.New(slog.NewJSONHandler(&buf, nil)))

	merged, err := r.Search(context.Background(), SearchParams{
		Query:   "q",
		Filters: SearchFilters{PublishedAfter: "2020-01-01T00:00:00Z", StrictPublishedAt: true},
	}, nil, nil)
	require.NoError(t, err)
	assert.Empty(t, merged.Results)
	assert.Contains(t, buf.String(), logMsgAllRowsDropped)
	assert.Contains(t, buf.String(), `"upstream_result_count":1`)
}
