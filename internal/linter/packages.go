package linter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/doc/comment"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/module"
	"golang.org/x/tools/go/packages"
)

type packageResult struct {
	pkg *types.Package
	err error
}

type packageKey struct {
	dir  string
	path string
}

type packageLoader struct {
	gate  chan struct{}
	cache map[packageKey]packageResult
}

type packageLookup func(string, []string) map[string]packageResult

func (l *packageLoader) lookup() (packageLookup, context.CancelFunc) {
	var ctx context.Context
	var cancel context.CancelFunc
	lookup := func(dir string, paths []string) map[string]packageResult {
		if ctx == nil {
			ctx, cancel = context.WithTimeout(
				context.Background(),
				30*time.Second,
			) // #nosec G118 -- The caller runs the returned cleanup.
		}
		return l.load(ctx, dir, paths)
	}
	return lookup, func() {
		if cancel != nil {
			cancel()
		}
	}
}

func newPackageLoader() *packageLoader {
	loader := &packageLoader{gate: make(chan struct{}, 1), cache: make(map[packageKey]packageResult)}
	loader.gate <- struct{}{}
	return loader
}

func (l *packageLoader) load(ctx context.Context, dir string, paths []string) map[string]packageResult {
	results := make(map[string]packageResult, len(paths))
	select {
	case <-ctx.Done():
		for _, path := range paths {
			results[path] = packageResult{err: ctx.Err()}
		}
		return results
	case <-l.gate:
	}
	defer func() { l.gate <- struct{}{} }()
	if err := ctx.Err(); err != nil {
		for _, path := range paths {
			results[path] = packageResult{err: err}
		}
		return results
	}
	var missing []string
	for _, path := range paths {
		if result, found := l.cache[packageKey{dir, path}]; found {
			results[path] = result
		} else if strings.HasSuffix(path, ".go") && sourceFileCollision(dir, path) {
			results[path] = packageResult{err: fmt.Errorf("package path %q names a local source file", path)}
		} else {
			missing = append(missing, path)
		}
	}
	if len(missing) == 0 {
		return results
	}

	cfg, err := packageConfig(ctx, dir)
	var loaded []*packages.Package
	if err == nil {
		loaded, err = packages.Load(cfg, missing...)
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	for _, pkg := range loaded {
		result := packageResult{pkg: pkg.Types}
		switch {
		case len(pkg.Errors) > 0:
			result.err = errors.New(pkg.Errors[0].Msg)
		case pkg.IllTyped || pkg.Types == nil || !pkg.Types.Complete():
			result.err = errors.New("package type information is incomplete")
		}
		results[pkg.PkgPath] = result
	}
	for _, path := range missing {
		result, found := results[path]
		if err != nil {
			result = packageResult{err: err}
		} else if !found {
			result.err = errors.New("package was not returned by the Go loader")
		}
		if result.err != nil {
			result.err = fmt.Errorf("load package %q: %w", path, result.err)
		}
		if ctx.Err() == nil {
			l.cache[packageKey{dir, path}] = result
		}
		results[path] = result
	}
	return results
}

func sourceFileCollision(dir, path string) bool {
	info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path)))
	return err == nil && !info.IsDir()
}

func packageConfig(ctx context.Context, dir string) (*packages.Config, error) {
	// Keep verified toolchain cache entries usable. This hostless file URL
	// makes cache misses fail locally on both Unix and Windows.
	const sumDB = "sum.golang.org file:///dev/null"
	cfg := &packages.Config{
		Context: ctx,
		Dir:     dir,
		Mode:    packages.NeedName | packages.NeedTypes | packages.NeedSyntax | packages.NeedImports,
		// Documentation must not fetch dependencies or change the module files.
		BuildFlags: []string{"-mod=readonly"},
		Env: append(
			os.Environ(),
			"GOPROXY=off",
			"GONOPROXY=none",
			"GOSUMDB="+sumDB,
			"GOVCS=*:off",
			"GOPACKAGESDRIVER=off",
		),
	}
	command := exec.CommandContext(ctx, "go", "env", "-json", "GOMOD", "GOWORK", "GOFLAGS")
	command.Dir, command.Env = dir, cfg.Env
	output, err := command.Output()
	if err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			return nil, fmt.Errorf("read Go environment: %w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("read Go environment: %w", err)
	}
	var environment struct{ GOMOD, GOWORK, GOFLAGS string }
	if err := json.Unmarshal(output, &environment); err != nil {
		return nil, fmt.Errorf("decode Go environment: %w", err)
	}
	root := filepath.Dir(environment.GOMOD)
	if environment.GOWORK != "" && environment.GOWORK != "off" {
		root = filepath.Dir(environment.GOWORK)
		// Readonly module mode still permits writes to go.work.sum.
		sum := environment.GOWORK + ".sum"
		content, err := os.ReadFile(sum) // #nosec G304 -- Go selected this workspace checksum file.
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("read workspace checksum file: %w", err)
		}
		cfg.Overlay = map[string][]byte{sum: content}
	}
	mode := ""
	for flag := range strings.FieldsSeq(environment.GOFLAGS) {
		if value, found := strings.CutPrefix(strings.Trim(flag, "\"'"), "-mod="); found {
			mode = value
		}
	}
	_, vendorErr := os.Stat(filepath.Join(root, "vendor", "modules.txt"))
	if mode == "vendor" || mode == "" && vendorErr == nil {
		cfg.BuildFlags = []string{"-mod=vendor"}
	}
	return cfg, nil
}

type externalTarget struct {
	path     string
	receiver string
	name     string
}

func (c *linkChecker) externalReference(reference string, hint *comment.DocLink) (handled, valid bool, err error) {
	root, _, _ := strings.Cut(reference, ".")
	_, imported := c.aliases[root]
	if !strings.Contains(reference, "/") && imported || c.referencePackage(reference) != nil {
		return false, false, nil
	}
	for index := strings.LastIndex(reference, "."); index >= 0; index = strings.LastIndex(reference[:index], ".") {
		if strings.Contains(reference, "/") && !strings.Contains(reference[:index], "/") {
			break
		}
		if c.referencePackage(reference[:index]) != nil {
			return false, false, nil
		}
	}
	targets := externalTargets(reference)
	if hint != nil && hint.Name != "" {
		if !externalPath(hint.ImportPath) {
			return true, false, nil
		}
		// Exported links have an unambiguous parse. Only shorter paths can
		// recover an internal receiver that Go parsed as part of the path.
		filtered := []externalTarget{{path: hint.ImportPath, receiver: hint.Recv, name: hint.Name}}
		for _, target := range targets {
			if len(target.path) < len(hint.ImportPath) {
				filtered = append(filtered, target)
			}
		}
		targets = filtered
	}
	if len(targets) == 0 {
		return false, false, nil
	}
	if c.dir == "" {
		return true, false, errors.New("original source directory is unavailable")
	}
	paths := make([]string, 0, len(targets))
	for _, target := range targets {
		paths = append(paths, target.path)
	}
	results := c.external(c.dir, paths)
	for _, target := range targets {
		result := results[target.path]
		if result.err != nil {
			err = result.err
			continue
		}
		return true, target.name == "" || hasSymbol(result.pkg, target.receiver, target.name), nil
	}
	return true, false, err
}

func externalTargets(reference string) []externalTarget {
	var targets []externalTarget
	if externalPath(reference) {
		targets = append(targets, externalTarget{path: reference})
	}
	for index := strings.LastIndex(reference, "."); index >= 0; index = strings.LastIndex(reference[:index], ".") {
		names := strings.Split(reference[index+1:], ".")
		if len(names) > 2 || !token.IsIdentifier(names[0]) || len(names) == 2 && !token.IsIdentifier(names[1]) {
			break
		}
		if !externalPath(reference[:index]) {
			continue
		}
		target := externalTarget{path: reference[:index], name: names[len(names)-1]}
		if len(names) == 2 {
			target.receiver = names[0]
		}
		targets = append(targets, target)
	}
	return targets
}

func externalPath(path string) bool {
	if _, standard := comment.DefaultLookupPackage(path); standard {
		return true
	}
	return strings.Contains(path, "/") && !strings.Contains(path, "...") && module.CheckImportPath(path) == nil
}
