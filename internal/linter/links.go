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
	aliases  map[string]string
	urls     *urlChecker
}

func newLinkChecker(pass *analysis.Pass, urls *urlChecker) linkChecker {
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
		aliases:  aliases,
		urls:     urls,
	}
}

func (c *linkChecker) check(pass *analysis.Pass, group *ast.CommentGroup, text string) {
	doc := c.parser.Parse(text)
	broken := make(map[string]int)
	var bareURLs map[string]int
	if c.urls != nil {
		bareURLs = make(map[string]int)
	}
	walkCommentText(doc.Content, func(content []comment.Text) {
		c.findTextLinks(content, broken, bareURLs)
	})
	for _, reference := range slices.Sorted(maps.Keys(broken)) {
		for _, pos := range linkPositions(group, reference, broken[reference]) {
			pass.Reportf(pos, "doc link '%s' is not valid", reference)
		}
	}
	if c.urls == nil {
		return
	}
	for _, url := range slices.Sorted(maps.Keys(bareURLs)) {
		c.urls.report(pass, group, url, bareURLs[url], func(line string) int {
			return countBareURL(line, url)
		})
	}
	for _, def := range doc.Links {
		if def.Used {
			c.urls.report(pass, group, def.URL, 1, func(line string) int {
				target, found := strings.CutPrefix(line, "["+def.Text+"]:")
				if found && strings.TrimSpace(target) == def.URL {
					return 1
				}
				return 0
			})
		}
	}
}

func walkCommentText(blocks []comment.Block, visit func([]comment.Text)) {
	for _, block := range blocks {
		switch block := block.(type) {
		case *comment.Paragraph:
			visit(block.Text)
		case *comment.Heading:
			visit(block.Text)
		case *comment.List:
			for _, item := range block.Items {
				walkCommentText(item.Content, visit)
			}
		}
	}
}

func countBareURL(line, target string) int {
	if !strings.Contains(line, target) {
		return 0
	}
	var parser comment.Parser
	count := 0
	walkCommentText(parser.Parse(line).Content, func(content []comment.Text) {
		for _, text := range content {
			if link, ok := text.(*comment.Link); ok && link.Auto && link.URL == target {
				count++
			}
		}
	})
	return count
}

func (c *linkChecker) findTextLinks(content []comment.Text, broken, bareURLs map[string]int) {
	for _, text := range content {
		if link, ok := text.(*comment.Link); ok && link.Auto && bareURLs != nil {
			bareURLs[link.URL]++
			continue
		}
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
