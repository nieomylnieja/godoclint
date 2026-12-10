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

godoclint checks two things:

- A comment for a single exported function, method, type, constant, or
  variable must start with its name. An article can precede the name. Missing
  comments are allowed. Go test functions in `_test.go` files are exempt from
  the name requirement.
- Symbol links in doc comments must resolve when they refer to the current
  package or a direct import. This includes links such as `[Reader.Read]` and
  `[io.Reader]`. The analyzer skips URL references and code blocks.

For example, the comment below starts with the wrong name and links to a symbol
that does not exist in the package:

```go
package sample

// Start calls [Missing].
func Run() {}
```
