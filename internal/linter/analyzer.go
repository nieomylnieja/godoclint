// Package linter analyzes Go documentation links and declaration comments.
package linter

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

// New returns an analyzer for Go documentation links and declaration comments.
func New() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: "godoclint",
		Doc:  "Checks Go doc links, unused link definitions, unbracketed references, comment prefixes, and web URLs.",
		URL:  "https://github.com/nieomylnieja/godoclint",
	}
	noCheckURLs := analyzer.Flags.Bool("no-check-urls", false, "skip HTTP and HTTPS link checks in Go doc comments")
	noCheckReferences := analyzer.Flags.Bool(
		"no-check-references",
		false,
		"skip unbracketed symbol checks in Go doc comments",
	)
	urls := newURLChecker()
	packages := newPackageLoader()
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		if *noCheckURLs {
			return run(pass, nil, packages, !*noCheckReferences)
		}
		return run(pass, urls, packages, !*noCheckReferences)
	}
	return analyzer
}

func run(pass *analysis.Pass, urls *urlChecker, packages *packageLoader, checkReferences bool) (any, error) {
	if len(pass.Files) == 0 {
		return nil, nil
	}
	lookup, cancel := packages.lookup()
	defer cancel()
	linter := docLinter{
		pass:            pass,
		links:           newLinkChecker(pass, urls, lookup),
		checkReferences: checkReferences,
	}
	for _, file := range pass.Files {
		isTestFile := strings.HasSuffix(pass.Fset.PositionFor(file.Pos(), false).Filename, "_test.go")
		linter.check(file.Doc, commentContext{})
		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.FuncDecl:
				context := commentContext{
					name:           decl.Name.Name,
					signature:      pass.TypesInfo.Defs[decl.Name].(*types.Func).Signature(),
					skipPrefix:     isTestFile && isTestFunc(pass.TypesInfo, decl),
					typeParameters: linter.typeParameters(decl.Type.TypeParams),
				}
				linter.check(decl.Doc, context)
				linter.checkTypeMembers(decl.Type, context.typeParameters)
			case *ast.GenDecl:
				linter.checkGenDecl(decl)
			}
		}
	}
	return nil, nil
}

func isTestFunc(info *types.Info, decl *ast.FuncDecl) bool {
	if decl.Recv != nil {
		return false
	}
	suffix, found := strings.CutPrefix(decl.Name.Name, "Test")
	first, _ := utf8.DecodeRuneInString(suffix)
	if !found || unicode.IsLower(first) {
		return false
	}

	sig := info.Defs[decl.Name].(*types.Func).Signature()
	if sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return false
	}
	ptr, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Pointer)
	if !ok {
		return false
	}
	typ, ok := types.Unalias(ptr.Elem()).(*types.Named)
	return ok && typ.Obj().Name() == "T" && typ.Obj().Pkg() != nil && typ.Obj().Pkg().Path() == "testing"
}

type docLinter struct {
	pass            *analysis.Pass
	links           linkChecker
	checkReferences bool
}

type commentContext struct {
	name           string
	signature      *types.Signature
	skipPrefix     bool
	typeParameters map[string]types.Type
}

func (l *docLinter) checkGenDecl(decl *ast.GenDecl) {
	if decl.Tok == token.IMPORT {
		return
	}
	grouped := decl.Lparen.IsValid()
	if grouped {
		l.check(decl.Doc, commentContext{})
	}

	for _, spec := range decl.Specs {
		var doc *ast.CommentGroup
		var context commentContext
		switch spec := spec.(type) {
		case *ast.TypeSpec:
			doc, context.name = spec.Doc, spec.Name.Name
			context.typeParameters = l.typeParameters(spec.TypeParams)
		case *ast.ValueSpec:
			doc = spec.Doc
			if len(spec.Names) == 1 {
				context.name = spec.Names[0].Name
			}
		}
		if !grouped {
			doc = decl.Doc
		}
		l.checkTypeMembers(spec, context.typeParameters)
		l.check(doc, context)
	}
}

func (l *docLinter) typeParameters(fields *ast.FieldList) map[string]types.Type {
	if fields == nil {
		return nil
	}
	parameters := make(map[string]types.Type)
	for _, field := range fields.List {
		for _, name := range field.Names {
			parameters[name.Name] = l.pass.TypesInfo.Defs[name].Type()
		}
	}
	return parameters
}

func (l *docLinter) checkTypeMembers(decl ast.Node, typeParameters map[string]types.Type) {
	ast.Inspect(decl, func(node ast.Node) bool {
		switch typ := node.(type) {
		case *ast.BlockStmt:
			return false
		case *ast.StructType:
			for _, field := range typ.Fields.List {
				context := commentContext{
					name:           fieldName(field, l.pass.TypesInfo),
					skipPrefix:     true,
					typeParameters: typeParameters,
				}
				l.check(field.Doc, context)
			}
		case *ast.InterfaceType:
			for _, method := range typ.Methods.List {
				context := commentContext{typeParameters: typeParameters}
				if len(method.Names) == 1 {
					context.name = method.Names[0].Name
					if object, ok := l.pass.TypesInfo.Defs[method.Names[0]].(*types.Func); ok {
						context.signature = object.Signature()
					}
				}
				l.check(method.Doc, context)
			}
		}
		return true
	})
}

func fieldName(field *ast.Field, info *types.Info) string {
	if len(field.Names) == 1 {
		return field.Names[0].Name
	}
	if len(field.Names) > 1 {
		return ""
	}
	var name string
	ast.Inspect(field.Type, func(node ast.Node) bool {
		if identifier, ok := node.(*ast.Ident); ok {
			if object, ok := info.Defs[identifier].(*types.Var); ok && object.Embedded() {
				name = object.Name()
				return false
			}
		}
		return true
	})
	return name
}

func (l *docLinter) check(group *ast.CommentGroup, context commentContext) {
	text := group.Text()
	if text == "" {
		return
	}
	if !context.skipPrefix && ast.IsExported(context.name) && !startsWithName(text, context.name) {
		l.pass.Reportf(group.Pos(), "comment should start with '%s'", context.name)
	}
	l.links.check(l.pass, group, text, context)
	if l.checkReferences {
		l.links.checkReferences(l.pass, group, text, context)
	}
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
