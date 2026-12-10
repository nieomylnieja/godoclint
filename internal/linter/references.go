package linter

import (
	"go/ast"
	"go/doc/comment"
	"go/token"
	"go/types"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

var (
	referencePattern     = regexp.MustCompile(`[\pL_][\pL\p{Nd}_]*(?:\.[\pL_][\pL\p{Nd}_]*)*`)
	referenceAtomPattern = regexp.MustCompile(`[\pL_](?:[\pL\p{Nd}_./~-]*[\pL\p{Nd}_])?`)
)

func (c *linkChecker) checkReferences(
	pass *analysis.Pass,
	group *ast.CommentGroup,
	text string,
	context commentContext,
) {
	doc := c.parser.Parse(text)
	references := make(map[string]int)
	first := len(doc.Content) > 0
	if first {
		_, first = doc.Content[0].(*comment.Paragraph)
	}
	walkCommentText(doc.Content, func(content []comment.Text) {
		for _, part := range content {
			plain, ok := part.(comment.Plain)
			if ok {
				prose := string(plain)
				if first {
					prose = withoutOpeningName(prose, context.name)
				}
				for _, match := range referenceMatches(prose) {
					reference := prose[match[0]:match[1]]
					if c.resolveReference(pass.Pkg, reference, context) != "" {
						references[reference]++
					}
				}
			}
			first = false
		}
	})
	for _, reference := range slices.Sorted(maps.Keys(references)) {
		target := c.resolveReference(pass.Pkg, reference, context)
		for _, pos := range referencePositions(group, reference, context.name, references[reference]) {
			pass.Reportf(pos, "potential reference '%s' should be enclosed in brackets as '[%s]'", reference, target)
		}
	}
}

func withoutOpeningName(text, name string) string {
	if name == "" {
		return text
	}
	start := strings.TrimLeftFunc(text, unicode.IsSpace)
	if end := strings.IndexFunc(start, unicode.IsSpace); end > 0 && start[:end] != name {
		switch start[:end] {
		case "A", "An", "The":
			start = strings.TrimLeftFunc(start[end:], unicode.IsSpace)
		}
	}
	match := referenceAtomPattern.FindStringIndex(start)
	if match != nil && match[0] == 0 && start[:match[1]] == name {
		return start[match[1]:]
	}
	return text
}

func referenceMatches(text string) [][]int {
	var matches [][]int
	brackets := 0
	previous := 0
	for _, match := range referenceTokens(text) {
		for _, r := range text[previous:match[0]] {
			switch r {
			case '[':
				brackets++
			case ']':
				if brackets > 0 {
					brackets--
				}
			}
		}
		word := text[match[0]:match[1]]
		if brackets == 0 && (strings.Contains(word, ".") || strings.IndexFunc(word, unicode.IsUpper) >= 0) {
			matches = append(matches, match)
		}
		previous = match[1]
	}
	return matches
}

func referenceTokens(text string) [][]int {
	var matches [][]int
	for _, atom := range referenceAtomPattern.FindAllStringIndex(text, -1) {
		word := text[atom[0]:atom[1]]
		if strings.Contains(word, "/") || strings.Contains(word, "-") && strings.Contains(word, ".") {
			matches = append(matches, atom)
			continue
		}
		for _, match := range referencePattern.FindAllStringIndex(word, -1) {
			matches = append(matches, []int{atom[0] + match[0], atom[0] + match[1]})
		}
	}
	return matches
}

func (c *linkChecker) resolveReference(pkg *types.Package, reference string, context commentContext) string {
	parts := strings.Split(reference, ".")
	if local := context.localType(parts[0]); local != nil {
		if len(parts) == 2 {
			return c.variableMember(pkg, local, parts[1])
		}
		return ""
	}
	if len(parts) == 1 {
		if hasSymbol(pkg, "", reference) {
			return reference
		}
		return ""
	}
	for index := strings.LastIndex(reference, "."); index >= 0; index = strings.LastIndex(reference[:index], ".") {
		qualifier := reference[:index]
		imported := c.referencePackage(qualifier)
		if imported != nil {
			names := strings.Split(reference[index+1:], ".")
			if len(names) == 1 && hasSymbol(imported, "", names[0]) ||
				len(names) == 2 && hasSymbol(imported, names[0], names[1]) {
				return reference
			}
			return ""
		}
	}
	if len(parts) != 2 {
		return ""
	}
	if hasSymbol(pkg, parts[0], parts[1]) {
		return reference
	}
	if variable, ok := pkg.Scope().Lookup(parts[0]).(*types.Var); ok {
		return c.variableMember(pkg, variable.Type(), parts[1])
	}
	return ""
}

func (c *linkChecker) referencePackage(qualifier string) *types.Package {
	if path, found := c.aliases[qualifier]; found {
		if path == "" {
			return nil
		}
		return c.packages[path]
	}
	if path, found := c.parser.LookupPackage(qualifier); found {
		return c.packages[path]
	}
	return c.packages[qualifier]
}

func (c commentContext) localType(name string) types.Type {
	if parameter := c.typeParameters[name]; parameter != nil {
		return parameter
	}
	if c.signature == nil {
		return nil
	}
	if receiver := c.signature.Recv(); receiver != nil && receiver.Name() == name {
		return receiver.Type()
	}
	for _, tuple := range []*types.Tuple{c.signature.Params(), c.signature.Results()} {
		for variable := range tuple.Variables() {
			if variable.Name() == name {
				return variable.Type()
			}
		}
	}
	for _, list := range []*types.TypeParamList{c.signature.TypeParams(), c.signature.RecvTypeParams()} {
		for parameter := range list.TypeParams() {
			if parameter.Obj().Name() == name {
				return parameter
			}
		}
	}
	return nil
}

func (c *linkChecker) variableMember(pkg *types.Package, typ types.Type, member string) string {
	typ = types.Unalias(typ)
	if pointer, ok := typ.(*types.Pointer); ok {
		typ = types.Unalias(pointer.Elem())
	}
	named, ok := typ.(*types.Named)
	if !ok || named.Obj().Pkg() == nil || !hasSymbol(named.Obj().Pkg(), named.Obj().Name(), member) {
		return ""
	}
	name := named.Obj().Name()
	if owner := named.Obj().Pkg(); owner != pkg {
		qualifier := owner.Path()
		if c.referencePackage(qualifier) != owner {
			qualifier = ""
			for _, alias := range slices.Sorted(maps.Keys(c.aliases)) {
				if c.aliases[alias] == owner.Path() {
					qualifier = alias
					break
				}
			}
			if qualifier == "" {
				return ""
			}
		}
		name = qualifier + "." + name
	}
	return name + "." + member
}

// Match whole references in the source. If code blocks or normalized text make
// the occurrence count ambiguous, use the comment start as the existing link check does.
func referencePositions(group *ast.CommentGroup, reference, name string, count int) []token.Pos {
	var positions []token.Pos
	for index, line := range group.List {
		text := strings.TrimPrefix(strings.TrimPrefix(line.Text, "//"), "/*")
		if index == 0 {
			text = withoutOpeningName(text, name)
		}
		offset := strings.Index(line.Text, text)
		for _, match := range referenceMatches(text) {
			if text[match[0]:match[1]] == reference {
				positions = append(positions, line.Pos()+token.Pos(offset+match[0]))
			}
		}
	}
	if len(positions) != count {
		return []token.Pos{group.Pos()}
	}
	return positions
}
