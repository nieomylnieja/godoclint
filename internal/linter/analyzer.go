package linter

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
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
	linter := &Linter{}
	linter.Analyzer = &analysis.Analyzer{
		Name:     "godoclint",
		Doc:      "Checks that code docs are valid.",
		URL:      "https://github.com/nieomylnieja/godoclint",
		Run:      linter.run,
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
	return linter
}

type Linter struct {
	Analyzer *analysis.Analyzer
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

	if pass.TypesInfo == nil {
		return nil, fmt.Errorf("%T extracted from %T is nil", pass.TypesInfo, pass)
	}
	definitions := definitionsMapToSortedSlice(pass.TypesInfo.Defs)
	exportedNames := make(map[string]bool)
	for _, definition := range definitions {
		if definition.IsExported() {
			exportedNames[definition.Name] = true
		}
	}

	// Use go/doc/comment package! This is madness by hand...
	// https://pkg.go.dev/go/doc/comment@master
	for cursor := range ins.Root().Preorder((*ast.CommentGroup)(nil)) {
		comments := cursor.Node().(*ast.CommentGroup)
		l.lintCommentGroup(pass, comments, cursor.Parent().Node(), definitions)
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
				if !exportedNames[link] {
					pass.Reportf(comment.Pos(), "doc link '[%s]' is not valid", link)
				}
			}
		}
	}
	return nil, nil
}

// lintCommentGroup in order to work efficiently requires definitions to be sorted by position in ascending order.
func (l *Linter) lintCommentGroup(
	pass *analysis.Pass,
	comments *ast.CommentGroup,
	parent ast.Node,
	definitions []*ast.Ident,
) {
	if len(comments.List) == 0 {
		return
	}
	defName := commentedDefinitionName(comments, parent, definitions)
	if defName != "" && findFirstWordInComment(comments.List[0].Text) != defName {
		pass.Reportf(comments.Pos(), "comment should start with '%s'", defName)
	}
}

func commentedDefinitionName(comments *ast.CommentGroup, parent ast.Node, definitions []*ast.Ident) string {
	if decl, ok := parent.(*ast.GenDecl); ok && decl.Tok == token.VAR && decl.Doc == comments &&
		!decl.Lparen.IsValid() {
		name := decl.Specs[0].(*ast.ValueSpec).Names[0]
		if name.IsExported() {
			return name.Name
		}
		return ""
	}

	defPos := comments.End() + 1
	var name string
	for _, def := range definitions {
		if def.Pos() == defPos && def.IsExported() {
			name = def.Name
		}
		// If we failed to match an exact position,
		// we try to match the position of the underlying object declaration node.
		if def.Pos() > defPos {
			if def.Obj != nil {
				if node, ok := def.Obj.Decl.(ast.Node); ok && node.Pos() == defPos {
					name = def.Name
				}
			}
			break
		}
	}
	return name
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
