package linter

import (
	"errors"
	"fmt"
	"go/ast"
	"go/doc"
	"go/types"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

func New() *Linter {
	linter := &Linter{
		nodesCache: make(map[string]bool),
	}
	linter.Analyzer = &analysis.Analyzer{
		Name:     "godoclint",
		Doc:      "Checks that code docs are valid.",
		URL:      "https://github.com/nieomylnieja/go-doc-lint",
		Run:      linter.run,
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
	return linter
}

type Linter struct {
	Analyzer   *analysis.Analyzer
	nodesCache map[string]bool
	// stripTestComments instructs Linter to strip "want" comments used by analysistest package.
	stripTestComments bool
}

func (l *Linter) SetStripTestComments() {
	l.stripTestComments = true
}

var goDocLinkRegexp = regexp.MustCompile(`\[[A-Z]\S*]`)

func (l *Linter) run(pass *analysis.Pass) (interface{}, error) {
	ins, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, errors.New("couldn't get *inspector.Inspector from analysis.Pass.ResultOf")
	}

	nodeFilter := []ast.Node{
		(*ast.CommentGroup)(nil),
	}

	if pass.TypesInfo == nil {
		return nil, fmt.Errorf("%T extracted from %T is nil", pass.TypesInfo, pass)
	}
	definitions := definitionsMapToSortedSlice(pass.TypesInfo.Defs)

	docPkg, err := doc.NewFromFiles(pass.Fset, pass.Files, "")
	if err != nil {
		return nil, fmt.Errorf("failed to parse package documentation: %v", err)
	}
	fmt.Println(docPkg.Doc)

	// Use go/doc/comment package! This is madness by hand...
	// https://pkg.go.dev/go/doc/comment@master
	ins.Preorder(nodeFilter, func(node ast.Node) {
		comments := node.(*ast.CommentGroup)
		l.lintCommentGroup(pass, comments, definitions)
		for _, comment := range comments.List {
			text := comment.Text
			if l.stripTestComments {
				ci := strings.LastIndex(text, "// want ")
				if ci != -1 {
					text = text[:ci]
				}
			}
			links := goDocLinkRegexp.FindAllString(text, -1)
			for _, link := range links {
				link = link[1 : len(link)-1]
				if !l.lintLink(pass, link) {
					pass.Reportf(comment.Pos(), "doc link '[%s]' is not valid", link)
				}
			}
		}
	})
	return nil, nil
}

// lintCommentGroup in order to work efficiently requires definitions to be sorted by position in ascending order.
func (l *Linter) lintCommentGroup(pass *analysis.Pass, comments *ast.CommentGroup, definitions []*ast.Ident) {
	if len(comments.List) == 0 {
		return
	}
	defPos := comments.End() + 1
	var defName string
	for _, def := range definitions {
		if def.Pos() == defPos && def.IsExported() {
			defName = def.Name
		}
		// If we failed to match an exact position,
		// we try to match the position of the underlying object declaration node.
		if def.Pos() > defPos {
			if node, ok := def.Obj.Decl.(ast.Node); ok {
				if node.Pos() == defPos {
					defName = def.Name
				}
			}
			break
		}
	}
	if defName == "" {
		return
	}
	firstWord := findFirstWordInComment(comments.List[0].Text)
	if firstWord != defName {
		pass.Reportf(comments.Pos(), "comment should start with '%s'", defName)
	}
}

func (l *Linter) lintLink(pass *analysis.Pass, link string) bool {
	if l.nodesCache[link] {
		return true
	}
	for def := range pass.TypesInfo.Defs {
		if !def.IsExported() {
			continue
		}
		if link == def.Name {
			l.nodesCache[link] = true
			return true
		}
	}
	return false
}

func findFirstWordInComment(comment string) string {
	// Either '//' or '/*' followed by a space or newline and at least one character.
	if len(comment) < 4 {
		return ""
	}
	if comment[:2] == "/*" {
		wordStartIdx := -1
		for i := 2; i < len(comment); i++ {
			if unicode.IsSpace(rune(comment[i])) {
				if wordStartIdx != -1 {
					return comment[wordStartIdx:i]
				}
				continue
			}
			if wordStartIdx == -1 {
				wordStartIdx = i
			}
		}
		return ""
	}
	// Must start with '//'.
	for i := 3; i < len(comment); i++ {
		if unicode.IsSpace(rune(comment[i])) {
			return comment[3:i]
		}
	}
	return ""
}

func definitionsMapToSortedSlice(defsMap map[*ast.Ident]types.Object) []*ast.Ident {
	defsSlice := make([]*ast.Ident, 0, len(defsMap))
	for def := range defsMap {
		defsSlice = append(defsSlice, def)
	}
	slices.SortFunc(defsSlice, func(d1, d2 *ast.Ident) int { return int(d1.Pos() - d2.Pos()) })
	return defsSlice
}
