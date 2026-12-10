package linter_test

import (
	"embed"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/nieomylnieja/godoclint/internal/linter"
)

//go:embed testdata/urls/*/*.go
var urlFixtures embed.FS

func TestAnalyzer(t *testing.T) {
	analyzer := linter.New()
	if err := analyzer.Flags.Set("no-check-urls", "true"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), analyzer, "sample", "missing")
}

func TestAnalyzerReferencesDisabled(t *testing.T) {
	analyzer := linter.New()
	for _, flag := range []string{"no-check-urls", "no-check-references"} {
		if err := analyzer.Flags.Set(flag, "true"); err != nil {
			t.Fatal(err)
		}
	}
	analysistest.Run(t, analysistest.TestData(), analyzer, "referencesdisabled")
}

func TestAnalyzerURLChecks(t *testing.T) {
	var mu sync.Mutex
	requests := make(map[string]int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests[r.URL.RequestURI()]++
		mu.Unlock()

		switch r.URL.Path {
		case "/redirect":
			http.Redirect(w, r, "/gone", http.StatusMovedPermanently)
		case "/bad-redirect":
			w.Header().Set("Location", "%")
			w.WriteHeader(http.StatusFound)
		case "/found", "/missing-extra":
			w.WriteHeader(http.StatusOK)
		case "/gone":
			if r.Referer() != "" {
				t.Error("redirected request included a Referer header")
			}
			w.WriteHeader(http.StatusGone)
		case "/restricted":
			w.WriteHeader(http.StatusForbidden)
		case "/limited":
			w.WriteHeader(http.StatusTooManyRequests)
		case "/unavailable":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)

	fixtures := make(map[string]string)
	for _, path := range []string{"disabled/disabled.go", "sample/links.go", "another/another.go"} {
		source, err := urlFixtures.ReadFile("testdata/urls/" + path)
		if err != nil {
			t.Fatal(err)
		}
		fixtures[path] = strings.ReplaceAll(string(source), "http://link-test.invalid", server.URL)
	}
	dir, cleanup, err := analysistest.WriteFiles(fixtures)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)

	analysistest.Run(t, dir, linter.New(), "sample", "another")

	analyzer := linter.New()
	if err := analyzer.Flags.Set("no-check-urls", "true"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, analyzer, "disabled")

	want := map[string]int{
		"/missing":                1,
		"/missing-extra":          1,
		"/redirect?token=example": 1,
		"/bad-redirect":           1,
		"/gone":                   1,
		"/found":                  1,
		"/restricted":             1,
		"/limited":                1,
		"/unavailable":            1,
	}
	mu.Lock()
	defer mu.Unlock()
	if !maps.Equal(requests, want) {
		t.Errorf("HTTP request counts = %v, want %v", requests, want)
	}
}
