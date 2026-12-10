package referencesdisabled

type Teacher struct{}

func fooBar() {}

// Wrong mentions Teacher, fooBar, and [Missing]. // want "comment should start with 'Disabled'" "doc link '\\[Missing\\]' is not valid"
func Disabled() {}

// InternalValidation uses [missingFoo]. // want "doc link '\\[missingFoo\\]' is not valid"
func InternalValidation() {}
