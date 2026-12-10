package linter

import (
	"context"
	"go/ast"
	"go/token"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/tools/go/analysis"
)

type urlChecker struct {
	client http.Client
	active chan struct{}

	mu     sync.Mutex
	checks map[string]func() int
}

func newURLChecker() *urlChecker {
	return &urlChecker{
		client: http.Client{
			Timeout: 5 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return http.ErrUseLastResponse
				}
				// The previous URL can contain a signed query string.
				req.Header.Del("Referer")
				return nil
			},
		},
		active: make(chan struct{}, 8),
		checks: make(map[string]func() int),
	}
}

func (c *urlChecker) report(
	pass *analysis.Pass, group *ast.CommentGroup, rawURL string, count int, matches func(string) int,
) {
	if !strings.HasPrefix(rawURL, "https://") && !strings.HasPrefix(rawURL, "http://") {
		return
	}
	target, _, _ := strings.Cut(rawURL, "#")
	parsed, err := url.Parse(target)
	if err != nil {
		return
	}
	status := c.status(target)
	if status != http.StatusNotFound && status != http.StatusGone {
		return
	}
	parsed.User = nil
	parsed.RawQuery = ""
	parsed.ForceQuery = false
	for _, pos := range urlPositions(pass.Fset.File(group.Pos()), group, count, matches) {
		pass.Reportf(pos, "doc URL %q returned HTTP %d", parsed.String(), status)
	}
}

// Go's doc parser does not preserve source positions. Fall back to the start
// of the comment when source text and parsed links do not match unambiguously.
func urlPositions(file *token.File, group *ast.CommentGroup, parsedCount int, matches func(string) int) []token.Pos {
	positions := make([]token.Pos, 0, parsedCount)
	count := 0
	for _, c := range group.List {
		text, block := strings.CutPrefix(c.Text, "/*")
		if block {
			text = strings.TrimSuffix(text, "*/")
		} else {
			text = strings.TrimPrefix(text, "//")
		}
		firstLine := file.PositionFor(c.Pos(), false).Line
		for i, line := range strings.Split(text, "\n") {
			if n := matches(strings.TrimSpace(line)); n > 0 {
				pos := c.Pos()
				if i > 0 {
					pos = file.LineStart(firstLine + i)
				}
				positions = append(positions, pos)
				count += n
			}
		}
	}
	if count != parsedCount {
		return []token.Pos{group.Pos()}
	}
	return positions
}

func (c *urlChecker) status(target string) int {
	c.mu.Lock()
	check, found := c.checks[target]
	if !found {
		check = sync.OnceValue(func() int { return c.fetchStatus(target) })
		c.checks[target] = check
	}
	c.mu.Unlock()
	return check()
}

func (c *urlChecker) fetchStatus(target string) int {
	c.active <- struct{}{}
	defer func() { <-c.active }()

	// Analysis passes have no caller context. The client timeout bounds the request.
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
	if err != nil {
		return 0
	}
	response, err := c.client.Do(request)
	if err != nil {
		return 0
	}
	// The response headers provide the status. The body can be arbitrarily large.
	_ = response.Body.Close()
	return response.StatusCode
}
