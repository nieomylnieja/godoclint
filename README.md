# godoclint

godoclint checks Go documentation links and the opening names of declaration
comments.

## Install

```sh
go install ./cmd/godoclint
```

## Usage

From the Go module you want to check, run:

```sh
godoclint ./...
```

- A comment for a single exported function, method, type, constant, or
  variable must start with its name. An article can precede the name. Missing
  comments are allowed. Go test functions in `_test.go` files are exempt from
  the name requirement.
- Symbol links in doc comments must resolve, including links to packages that
  are not imported. This includes links such as `[Reader.Read]` and
  `[io.Reader]`, as well as internal references such as `[fooBar]` and
  `[Teacher.privateField]`. The analyzer skips code blocks.
- Potential symbol references in doc comments must use brackets. The check
  resolves names with uppercase letters, including `Teacher`, `fooBar`, and
  `HTTP`, and qualified names such as `io.Reader` and `Teacher.Name`.
- Reference link definitions must be used within the same doc comment.

For example, the comment below starts with the wrong name and links to a symbol
that does not exist in the package:

```go
package sample

// Start calls [Missing].
func Run() {}
```

### Check symbol references

The reference check includes internal symbols and words at sentence starts.
It ignores bare lowercase words, unknown names, existing bracketed references,
URLs, directives, and code blocks. The declaration's opening name is exempt.
The check also covers field and interface method documentation.

For example, `// Run calls fooBar.` produces a warning if `fooBar` exists in
the package. Write `// Run calls [fooBar].` to mark the reference explicitly.
Some editors support internal references even though standard Go documentation
does not link unexported symbols.
Bracketed internal references must resolve, including when reference warnings
are disabled. Named web links and code blocks are exempt.

For a receiver or parameter such as `t *Teacher`, a reference to `t.Name`
produces a suggestion to use `[Teacher.Name]`.

The check uses name resolution and can confuse ordinary words with symbols.
For example, the word `Error` produces a warning if the package defines that
name. To disable reference warnings, run:

```sh
godoclint -no-check-references ./...
```

### Check unimported packages

For a bracketed link to an unimported package, godoclint loads type information
with the current Go environment from the module directory. If module metadata
is unavailable, it uses the physical source directory. Use a standard
package name, such as `[os.Open]`, or a full import path, such as
`[net/http.Client.Do]`.

The check uses local source and cached dependencies. It does not download
dependencies or change module files. It caches package results per lookup
directory. Loads share a 30-second context deadline per analyzed package,
starting at the first lookup and including time spent waiting for another load.
A missing symbol produces an invalid-link diagnostic.
An unavailable or broken package produces a separate
diagnostic that says the link could not be validated.

### Check reference link definitions

godoclint reports a reference definition such as `[guide]: https://example.com`
when the doc comment does not use `[guide]`. Remove unused definitions or use
their labels in the comment. A reference inside a code block does not count
as a use. Definitions inside code blocks are ignored.

This check runs even with `-no-check-urls` or `-no-check-references`.

### Check web links

By default, godoclint sends HTTP requests to the URLs in documentation comments.
Run the online check on Go source you trust. To skip HTTP requests, run

```sh
godoclint -no-check-urls ./...
```

The check follows redirects and reports HTTP 404 (Not Found) and 410 (Gone)
responses. It checks bare HTTP and HTTPS URLs and link definitions that the
comment uses. It reports broken named links at their definitions when it can
identify the source line.

The check treats network failures, access restrictions, rate limits, and other
HTTP responses as inconclusive. It allows up to eight concurrent requests and
five seconds per URL, including redirects.
