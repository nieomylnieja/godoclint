package linter

import (
	"go/ast"
	"go/doc/comment"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type linkChecker struct {
	parser   comment.Parser
	packages map[string]*types.Package
}

func newLinkChecker(pass *analysis.Pass) linkChecker {
	aliases := make(map[string]string)
	packages := map[string]*types.Package{
		"":              pass.Pkg,
		pass.Pkg.Path(): pass.Pkg,
	}
	for _, pkg := range pass.Pkg.Imports() {
		packages[pkg.Path()] = pkg
	}

	for _, file := range pass.Files {
		for _, spec := range file.Imports {
			imported := pass.TypesInfo.PkgNameOf(spec)
			if imported == nil || imported.Name() == "_" || imported.Name() == "." {
				continue
			}
			name, path := imported.Name(), imported.Imported().Path()
			if previous, found := aliases[name]; found && previous != path {
				aliases[name] = ""
				continue
			}
			aliases[name] = path
		}
	}

	return linkChecker{
		parser: comment.Parser{
			LookupPackage: func(name string) (string, bool) {
				if path, found := aliases[name]; found {
					return path, path != ""
				}
				return "", name == pass.Pkg.Name()
			},
			// Keep unresolved local symbols in the parsed doc so we can report them.
			LookupSym: func(_, _ string) bool { return true },
		},
		packages: packages,
	}
}

func (c *linkChecker) check(pass *analysis.Pass, group *ast.CommentGroup, text string) {
	broken := make(map[string]int)
	c.findBrokenLinks(c.parser.Parse(text).Content, broken)
	for _, reference := range slices.Sorted(maps.Keys(broken)) {
		for _, pos := range linkPositions(group, reference, broken[reference]) {
			pass.Reportf(pos, "doc link '%s' is not valid", reference)
		}
	}
}

func (c *linkChecker) findBrokenLinks(blocks []comment.Block, broken map[string]int) {
	for _, block := range blocks {
		switch block := block.(type) {
		case *comment.Paragraph:
			c.findBrokenTextLinks(block.Text, broken)
		case *comment.Heading:
			c.findBrokenTextLinks(block.Text, broken)
		case *comment.List:
			for _, item := range block.Items {
				c.findBrokenLinks(item.Content, broken)
			}
		}
	}
}

func (c *linkChecker) findBrokenTextLinks(content []comment.Text, broken map[string]int) {
	for _, text := range content {
		link, ok := text.(*comment.DocLink)
		if !ok || link.Name == "" {
			continue
		}
		// Unimported packages can appear in doc links without providing type information.
		pkg := c.packages[link.ImportPath]
		if pkg == nil || hasSymbol(pkg, link.Recv, link.Name) {
			continue
		}
		var label strings.Builder
		for _, part := range link.Text {
			if plain, ok := part.(comment.Plain); ok {
				label.WriteString(string(plain))
			}
		}
		broken["["+label.String()+"]"]++
	}
}

// The parser provides no source offsets. Use the comment start if the raw
// text contains an occurrence that the parser did not recognize as a link.
func linkPositions(group *ast.CommentGroup, reference string, parsedCount int) []token.Pos {
	positions := make([]token.Pos, 0, parsedCount)
	var count int
	for _, line := range group.List {
		if occurrences := strings.Count(line.Text, reference); occurrences > 0 {
			positions = append(positions, line.Pos())
			count += occurrences
		}
	}
	if count != parsedCount {
		return []token.Pos{group.Pos()}
	}
	return positions
}

func hasSymbol(pkg *types.Package, receiver, name string) bool {
	if receiver == "" {
		return pkg.Scope().Lookup(name) != nil
	}
	typ, ok := pkg.Scope().Lookup(receiver).(*types.TypeName)
	if !ok {
		return false
	}
	member, index, _ := types.LookupFieldOrMethod(typ.Type(), true, pkg, name)
	if field, ok := member.(*types.Var); ok {
		// Go doc links use the declaring type for named struct fields.
		return len(index) == 1 && !field.Embedded()
	}
	return member != nil
}
