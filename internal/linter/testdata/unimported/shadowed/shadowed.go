package shadowed

import example "io"

var _ example.Reader

type record struct{ OnlyLocal int }

var os record

// LocalVariable uses [os.OnlyLocal].
func LocalVariable() {}

// MissingLocalMember uses [os.Missing]. // want "doc link '\\[os.Missing\\]' is not valid"
func MissingLocalMember() {}

// DomainPrefix uses [example.com/docs/target.Widget].
func DomainPrefix() {}

// MissingDomainSymbol uses [example.com/docs/target.Missing]. // want "doc link '\\[example.com/docs/target.Missing\\]' is not valid"
func MissingDomainSymbol() {}
