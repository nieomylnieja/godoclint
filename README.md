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
- Symbol links in doc comments must resolve when they refer to the current
  package or a direct import. This includes links such as `[Reader.Read]` and
  `[io.Reader]`. The analyzer skips code blocks.

For example, the comment below starts with the wrong name and links to a symbol
that does not exist in the package:

```go
package sample

// Start calls [Missing].
func Run() {}
```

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
