package linter

import (
	"go/ast"
	"go/doc/comment"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

var bracketedReferencePattern = regexp.MustCompile(`\[\*?([^\\\[\]\s]+)\]`)

type unavailableLink struct {
	err   error
	count int
}

type linkChecker struct {
	parser   comment.Parser
	packages map[string]*types.Package
	aliases  map[string]string
	urls     *urlChecker
	external packageLookup
	dir      string
}

func newLinkChecker(pass *analysis.Pass, urls *urlChecker, external packageLookup) linkChecker {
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
		external: external,
		dir:      packageDirectory(pass),
	}
}

func (c *linkChecker) check(pass *analysis.Pass, group *ast.CommentGroup, text string, context commentContext) {
	doc := c.parser.Parse(text)
	broken := make(map[string]int)
	unavailable := make(map[string]unavailableLink)
	var bareURLs map[string]int
	if c.urls != nil {
		bareURLs = make(map[string]int)
	}
	walkCommentText(doc.Content, func(content []comment.Text) {
		c.findTextLinks(pass.Pkg, content, broken, bareURLs, unavailable, context)
	})
	for _, reference := range slices.Sorted(maps.Keys(broken)) {
		for _, pos := range linkPositions(group, reference, broken[reference]) {
			pass.Reportf(pos, "doc link '%s' is not valid", reference)
		}
	}
	for _, reference := range slices.Sorted(maps.Keys(unavailable)) {
		failure := unavailable[reference]
		for _, pos := range linkPositions(group, reference, failure.count) {
			pass.Reportf(pos, "cannot validate doc link '%s': %v", reference, failure.err)
		}
	}
	for _, def := range doc.Links {
		if !def.Used {
			pos := linkDefinitionPosition(pass.Fset.File(group.Pos()), group, doc.Links, def)
			pass.Reportf(pos, "reference link definition '[%s]' is not used", def.Text)
		} else if c.urls != nil {
			c.urls.report(pass, group, def.URL, 1, func(line string) int {
				return countLinkDefinition(line, def)
			})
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
}

// Duplicate definitions can have different usage, so preserve each occurrence's source position.
func linkDefinitionPosition(
	file *token.File, group *ast.CommentGroup, definitions []*comment.LinkDef, target *comment.LinkDef,
) token.Pos {
	count, index := 0, 0
	for _, def := range definitions {
		if def.Text == target.Text && def.URL == target.URL {
			if def == target {
				index = count
			}
			count++
		}
	}
	positions := urlPositions(file, group, count, func(line string) int {
		return countLinkDefinition(line, target)
	})
	if len(positions) != count {
		return group.Pos()
	}
	return positions[index]
}

func countLinkDefinition(line string, def *comment.LinkDef) int {
	target, found := strings.CutPrefix(line, "["+def.Text+"]:")
	if found && strings.TrimSpace(target) == def.URL {
		return 1
	}
	return 0
}

func packageDirectory(pass *analysis.Pass) string {
	if module := pass.Module; module != nil {
		if module.Replace != nil && module.Replace.Dir != "" {
			return module.Replace.Dir
		}
		if module.Dir != "" {
			return module.Dir
		}
	}
	for _, file := range pass.Files {
		name := pass.Fset.PositionFor(file.Pos(), false).Filename
		if strings.HasSuffix(name, ".go") {
			return filepath.Dir(name)
		}
	}
	return ""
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

func (c *linkChecker) findTextLinks(
	pkg *types.Package,
	content []comment.Text,
	broken, bareURLs map[string]int,
	unavailable map[string]unavailableLink,
	context commentContext,
) {
	for _, text := range content {
		if plain, ok := text.(comment.Plain); ok {
			c.findInternalLinks(pkg, string(plain), broken, unavailable, context, nil)
			continue
		}
		if link, ok := text.(*comment.Link); ok && link.Auto && bareURLs != nil {
			bareURLs[link.URL]++
			continue
		}
		link, ok := text.(*comment.DocLink)
		if !ok {
			continue
		}
		var label strings.Builder
		for _, part := range link.Text {
			if plain, ok := part.(comment.Plain); ok {
				label.WriteString(string(plain))
			}
		}
		root, _, _ := strings.Cut(strings.TrimPrefix(label.String(), "*"), ".")
		if link.Name == "" || context.localType(root) != nil || c.packages[link.ImportPath] == nil {
			c.findInternalLinks(pkg, "["+label.String()+"]", broken, unavailable, context, link)
			continue
		}
		pkg := c.packages[link.ImportPath]
		if hasSymbol(pkg, link.Recv, link.Name) {
			continue
		}
		broken["["+label.String()+"]"]++
	}
}

// Go's comment parser leaves unexported references as plain text.
func (c *linkChecker) findInternalLinks(
	pkg *types.Package,
	text string,
	broken map[string]int,
	unavailable map[string]unavailableLink,
	context commentContext,
	hint *comment.DocLink,
) {
	for _, match := range bracketedReferencePattern.FindAllStringSubmatchIndex(text, -1) {
		if !docLinkBoundary(text[:match[0]], true) || !docLinkBoundary(text[match[1]:], false) {
			continue
		}
		reference := text[match[2]:match[3]]
		label := text[match[0]:match[1]]
		valid, err := c.validBracketedReference(pkg, reference, hint, context)
		if err != nil {
			failure := unavailable[label]
			failure.err, failure.count = err, failure.count+1
			unavailable[label] = failure
		} else if !valid {
			broken[label]++
		}
	}
}

func (c *linkChecker) validBracketedReference(
	pkg *types.Package,
	reference string,
	hint *comment.DocLink,
	context commentContext,
) (bool, error) {
	parts := strings.Split(reference, ".")
	if !strings.Contains(reference, "/") {
		if local := context.localType(parts[0]); local != nil {
			if len(parts) == 1 {
				return true, nil
			}
			if len(parts) == 2 {
				member, _, _ := types.LookupFieldOrMethod(local, true, pkg, parts[1])
				return member != nil, nil
			}
			return false, nil
		}
		if pkg.Scope().Lookup(parts[0]) != nil {
			return c.resolveReference(pkg, reference, context) != "", nil
		}
	}
	if handled, valid, err := c.externalReference(reference, hint); handled {
		return valid, err
	}
	return !c.internalReference(reference) || types.Universe.Lookup(reference) != nil ||
		c.resolveReference(pkg, reference, context) != "", nil
}

func docLinkBoundary(text string, before bool) bool {
	if text == "" {
		return true
	}
	r, _ := utf8.DecodeRuneInString(text)
	if before {
		r, _ = utf8.DecodeLastRuneInString(text)
	}
	return unicode.IsPunct(r) || r == ' ' || r == '\t' || r == '\n'
}

func (c *linkChecker) internalReference(reference string) bool {
	if c.referencePackage(reference) != nil {
		return false
	}
	if _, found := comment.DefaultLookupPackage(reference); found {
		return false
	}
	qualifier, _, _ := strings.Cut(reference, ".")
	if path, imported := c.aliases[qualifier]; imported && path == "" {
		return false
	}
	for index := strings.LastIndex(reference, "."); index >= 0; index = strings.LastIndex(reference[:index], ".") {
		qualifier := reference[:index]
		if c.referencePackage(qualifier) != nil {
			reference = reference[index+1:]
			break
		}
		if _, found := comment.DefaultLookupPackage(qualifier); found {
			return false
		}
	}
	parts := strings.Split(reference, ".")
	if len(parts) > 3 {
		return false
	}
	for _, part := range parts {
		if !token.IsIdentifier(part) {
			return false
		}
	}
	return true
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
