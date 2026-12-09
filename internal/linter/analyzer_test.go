package linter_test

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/nieomylnieja/go-doc-lint/internal/linter"
)

func TestAnalyzer(t *testing.T) {
	l := linter.New()
	l.SetStripTestComments()
	testDataDir := getTestDataDir(t)
	analysistest.Run(t, testDataDir, l.Analyzer)
}

func getTestDataDir(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}
	return filepath.Join(wd, "test_data")
}
