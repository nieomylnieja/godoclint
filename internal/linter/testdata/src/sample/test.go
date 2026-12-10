package sample

import (
	"encoding/json"
	output "fmt"
	render "text/template"
)

var _ *render.Template

// Teacher is a teacher.
type Teacher struct {
	// Name identifies this [Teacher].
	Name string
}

// Teach teaches a class.
func (*Teacher) Teach() {}

// TestLinkInvalidSamePackage is a test function for [Student]. // want "doc link '\\[Student\\]' is not valid"
func TestLinkInvalidSamePackage() {}

// LocalLinks refers to [Teacher.Teach], [Teacher.Name], [*Teacher], and [sample.Teacher].
func LocalLinks() {}

type Substitute struct {
	Teacher
}

// PromotedLinks refers to [Substitute.Teach] and [Substitute.Name]. // want "doc link '\\[Substitute.Name\\]' is not valid"
func PromotedLinks() {}

// MissingMember calls [Teacher.Missing]. // want "doc link '\\[Teacher.Missing\\]' is not valid"
func MissingMember() {}

// ImportedLinks refers to [output.Println], [json.Decoder.Decode] and [*encoding/json.Decoder].
func ImportedLinks() {
	output.Println(json.Valid(nil))
}

// MissingImportSymbol refers to [output.Missing]. // want "doc link '\\[output.Missing\\]' is not valid"
func MissingImportSymbol() {}

// want +2 "doc link '\\[encoding/json.Decoder.Missing\\]' is not valid"

// MissingImportMethod refers to [encoding/json.Decoder.Missing].
func MissingImportMethod() {}

// AmbiguousImport uses [render.Missing], which has no unique package in the docs.
func AmbiguousImport() {}

// ExternalLinks refers to [os.Open] and [example.com/external.Widget].
func ExternalLinks() {}

// ReferenceLink links to the [GoGuide].
//
// [GoGuide]: https://go.dev/doc/
func ReferenceLink() {}

// ExampleText shows a code block.
//
//	labels := []string{"[Missing]"}
func ExampleText() {}

// ListLinks uses multiple paragraphs.
//
//   - First references [Teacher].
//   - Second references [Missing]. // want "doc link '\\[Missing\\]' is not valid"
func ListLinks() {}

// RepeatedText uses the same text in prose and a code block. // want "doc link '\\[Missing\\]' is not valid"
// The prose references [Missing].
//
//	labels := []string{"[Missing]"}
func RepeatedText() {}

// RepeatedLinks references the same missing name twice.
// The first reference is [Missing]. // want "doc link '\\[Missing\\]' is not valid"
// The second reference is [Missing]. // want "doc link '\\[Missing\\]' is not valid"
func RepeatedLinks() {}

var state = struct {
	// Ready refers to [Missing]. // want "doc link '\\[Missing\\]' is not valid"
	Ready bool
}{}

func takesState(_ struct {
	// Ready refers to [Missing]. // want "doc link '\\[Missing\\]' is not valid"
	Ready bool
}) {
}

// ScopeLink refers to [Temporary]. // want "doc link '\\[Temporary\\]' is not valid"
func ScopeLink() {
	Temporary := 0
	_ = Temporary
}

func nonDocComment() {
	// [Missing] occurs in an implementation comment.
}
