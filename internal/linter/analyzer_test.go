package linter_test

import (
	"bytes"
	"embed"
	"errors"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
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

func TestAnalyzerUnimportedPackages(t *testing.T) {
	var requests atomic.Int64
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(proxy.Close)
	t.Setenv("GOPROXY", proxy.URL)
	t.Setenv("GONOPROXY", "none")
	t.Setenv("GOPRIVATE", "example.invalid")
	dir := filepath.Join(analysistest.TestData(), "unimported")
	before, err := os.ReadFile(filepath.Join(dir, "go.mod")) // #nosec G304 -- The path is fixed test data.
	if err != nil {
		t.Fatal(err)
	}
	analyzer := linter.New()
	for _, flag := range []string{"no-check-urls", "no-check-references"} {
		if err := analyzer.Flags.Set(flag, "true"); err != nil {
			t.Fatal(err)
		}
	}
	analysistest.Run(t, dir, analyzer, "./sample", "./shadowed")
	if got := requests.Load(); got != 0 {
		t.Errorf("module proxy received %d requests, want none", got)
	}
	after, err := os.ReadFile(filepath.Join(dir, "go.mod")) // #nosec G304 -- The path is fixed test data.
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("analysis changed go.mod")
	}
	if _, err := os.Stat(filepath.Join(dir, "go.sum")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("go.sum exists or could not be checked: %v", err)
	}
}

func TestAnalyzerUnimportedWorkspace(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join(analysistest.TestData(), "workspace"))); err != nil {
		t.Fatal(err)
	}
	sumPath := filepath.Join(dir, "go.work.sum")
	before, err := os.ReadFile(sumPath) // #nosec G304 -- The file is inside the test's temporary directory.
	if err != nil {
		t.Fatal(err)
	}
	analyzer := linter.New()
	if err := analyzer.Flags.Set("no-check-urls", "true"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, dir, analyzer, "./sample")
	after, err := os.ReadFile(sumPath) // #nosec G304 -- The file is inside the test's temporary directory.
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("analysis changed go.work.sum")
	}
}

func TestAnalyzerUnimportedVendor(t *testing.T) {
	analyzer := linter.New()
	if err := analyzer.Flags.Set("no-check-urls", "true"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "vendored"), analyzer, "./sample")
}

func TestAnalyzerUnimportedModuleMode(t *testing.T) {
	t.Setenv("GOFLAGS", "-mod=readonly")
	analyzer := linter.New()
	if err := analyzer.Flags.Set("no-check-urls", "true"); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, filepath.Join(analysistest.TestData(), "modulemode"), analyzer, "./sample")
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
