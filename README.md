# godoclint

godoclint checks Go doc comments for incorrect opening names, broken symbol
and web links, unbracketed references, and unused link definitions.

## Install

```sh
go install ./cmd/godoclint
```

## Usage

From the Go module you want to check, run:

```sh
godoclint ./...
```

## Rules

Code blocks in doc comments are skipped.

### Check comment names

Comments for single exported declarations must start with the declared name:

```diff
-// Start runs the worker.
+// Run runs the worker.
 func Run() {}
```

Articles (`A`, `An`, `The`) are allowed before the name. Missing comments are
allowed. Go test functions in `_test.go` files are exempt from this rule.

### Check symbol links

Bracketed symbol links must resolve, including unexported symbols:

```diff
-// Read uses [io.Missing].
+// Read uses [io.Reader].
 func Read() {}
```

#### Check unimported packages

Imports are optional for links. Use a standard package name (`[os.Open]`) or
a full import path (`[net/http.Client.Do]`). Resolution uses the current Go
environment and cached dependencies without downloads or module changes.
Unavailable packages produce a separate validation diagnostic.

### Check symbol references

References to known symbols need brackets:

```diff
-// Run calls Stop.
+// Run calls [Stop].
 func Run() {}

 func Stop() {}
```

The check covers names with uppercase letters and qualified names, including
field and interface method docs. Opening declaration names, bare lowercase
words, and unknown names are ignored. Ordinary words that match symbols can
trigger warnings.

Disable these warnings with `godoclint -no-check-references ./...`.
Bracketed links are still checked.

### Check reference link definitions

Use a label in the same doc comment or remove its definition:

```diff
-// Run executes the operation.
+// Run executes the operation. See [Guide].
 //
 // [Guide]: https://example.com/guide
 func Run() {}
```

References in code blocks do not count as uses. This check stays active with
`-no-check-urls` or `-no-check-references`.

### Check web links

HTTP and HTTPS URLs are checked by default. If this URL returns HTTP 404 or 410,
godoclint reports it:

```go
// Help links to https://example.com/removed.
func Help() {}
```

The check follows redirects and covers bare URLs and used link definitions.
Other HTTP responses and network failures are inconclusive.

Run URL checks on source you trust. Skip HTTP requests with
`godoclint -no-check-urls ./...`.
