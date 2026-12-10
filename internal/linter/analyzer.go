package linter

import (
	"go/ast"
	"go/token"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

// New returns an analyzer for Go documentation links and declaration comments.
func New() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: "godoclint",
		Doc:  "Checks Go doc links, declaration comment prefixes, and web URLs.",
		URL:  "https://github.com/nieomylnieja/godoclint",
	}
	noCheckURLs := analyzer.Flags.Bool("no-check-urls", false, "skip HTTP and HTTPS link checks in Go doc comments")
	urls := newURLChecker()
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		if *noCheckURLs {
			return run(pass, nil)
		}
		return run(pass, urls)
	}
	return analyzer
}

func run(pass *analysis.Pass, urls *urlChecker) (any, error) {
	linter := docLinter{
		pass:  pass,
		links: newLinkChecker(pass, urls),
	}
	for _, file := range pass.Files {
		linter.check(file.Doc, "")
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				linter.check(decl.Doc, decl.Name.Name)
				linter.checkTypeMembers(decl.Type)
			case *ast.GenDecl:
				linter.checkGenDecl(decl)
			}
		}
	}
	return nil, nil
}

type docLinter struct {
	pass  *analysis.Pass
	links linkChecker
}

func (l *docLinter) checkGenDecl(decl *ast.GenDecl) {
	if decl.Tok == token.IMPORT {
		return
	}
	grouped := decl.Lparen.IsValid()
	if grouped {
		l.check(decl.Doc, "")
	}

	for _, spec := range decl.Specs {
		l.checkTypeMembers(spec)
		var doc *ast.CommentGroup
		var name string
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			doc, name = spec.Doc, spec.Name.Name
		case *ast.ValueSpec:
			doc = spec.Doc
			if len(spec.Names) == 1 {
				name = spec.Names[0].Name
			}
		}
		if !grouped {
			doc = decl.Doc
		}
		l.check(doc, name)
	}
}

func (l *docLinter) checkTypeMembers(decl ast.Node) {
	ast.Inspect(decl, func(node ast.Node) bool {
		switch typ := node.(type) {
		case *ast.BlockStmt:
			return false
		case *ast.StructType:
			for _, field := range typ.Fields.List {
				l.check(field.Doc, "")
			}
		case *ast.InterfaceType:
			for _, method := range typ.Methods.List {
				var name string
				if len(method.Names) == 1 {
					name = method.Names[0].Name
				}
				l.check(method.Doc, name)
			}
		}
		return true
	})
}

func (l *docLinter) check(group *ast.CommentGroup, name string) {
	text := group.Text()
	if text == "" {
		return
	}
	if ast.IsExported(name) && !startsWithName(text, name) {
		l.pass.Reportf(group.Pos(), "comment should start with '%s'", name)
	}
	l.links.check(l.pass, group, text)
}

func startsWithName(text, name string) bool {
	text = strings.TrimSpace(text)
	if end := strings.IndexFunc(text, unicode.IsSpace); end > 0 && text[:end] != name {
		switch text[:end] {
		case "A", "An", "The":
			text = strings.TrimSpace(text[end:])
		}
	}
	if strings.HasPrefix(text, "[") {
		name = "[" + name + "]"
	}
	rest, found := strings.CutPrefix(text, name)
	if !found {
		return false
	}

	next, _ := utf8.DecodeRuneInString(rest)
	return next != '_' && !unicode.IsLetter(next) && !unicode.IsDigit(next)
}
