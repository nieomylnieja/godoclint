// want +4 "reference link definition.*Unused.*is not used"

// Package referencesdisabled exercises disabled symbol warnings.
//
// [Unused]: https://example.com/unused
package referencesdisabled

type Teacher struct{}

func fooBar() {}

// Wrong mentions Teacher, fooBar, and [Missing]. // want "comment should start with 'Disabled'" "doc link '\\[Missing\\]' is not valid"
func Disabled() {}

// InternalValidation uses [missingFoo]. // want "doc link '\\[missingFoo\\]' is not valid"
func InternalValidation() {}
