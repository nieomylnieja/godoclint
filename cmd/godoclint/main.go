package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"

	"github.com/nieomylnieja/godoclint/internal/linter"
)

func main() {
	singlechecker.Main(linter.New().Analyzer)
}
