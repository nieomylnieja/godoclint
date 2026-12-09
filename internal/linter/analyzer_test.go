package linter_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/nieomylnieja/godoclint/internal/linter"
)

func TestAnalyzer(t *testing.T) {
	l := linter.New()
	l.SetStripTestComments()
	analysistest.Run(t, analysistest.TestData(), l.Analyzer, "sample", "missing")
}
