// cspell:words Résumé

package sample

import (
	"encoding/json"
	output "fmt"
	reader "io"
	io "strings"
	render "text/template"

	record "example.com/with-hyphen"
)

var _ *render.Template
var _ reader.Reader
var _ = io.NewReader
var _ record.Widget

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
// It also uses the ambiguous package link [render].
func AmbiguousImport() {}

// ExternalLinks refers to [os.Open] and [example.com/external.Widget]. // want "cannot validate doc link '\\[example.com/external.Widget\\]'"
func ExternalLinks() {}

// ReferenceLink links to the [GoGuide].
//
// [GoGuide]: https://go.dev/doc/
func ReferenceLink() {}

// want +6 "reference link definition.*Unused guide.*is not used"

// UnusedReference links to [Used].
//
// [Used]: https://example.com/used
//
// [Unused guide]: https://example.com/unused
func UnusedReference() {}

// want +7 "reference link definition.*Guide.*is not used"
// want +7 "reference link definition.*Guide.*is not used"

// DuplicateDefinitions links to [Guide].
//
// [Guide]: https://example.com/guide
//
// [Guide]: https://example.com/guide
// [Guide]: https://example.com/guide
func DuplicateDefinitions() {}

// want +6 "reference link definition.*UnusedInCode.*is not used"

// CodeReference shows a reference in a code block.
//
//	[UnusedInCode]
//
// [UnusedInCode]: https://example.com/unused
func CodeReference() {}

// CodeDefinition shows a reference definition in a code block.
//
//	[Example]: https://example.com/unused
func CodeDefinition() {}

// ExampleText shows a code block.
//
//	labels := []string{"[Missing]"}
func ExampleText() {}

// ListLinks uses multiple paragraphs.
//
//   - The first item references [Teacher].
//   - The second item references [Missing]. // want "doc link '\\[Missing\\]' is not valid"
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

func fooBar() {}
func foobar() {}

type HTTP struct{}

type internalTeacher struct {
	fooBar string
}

func (*internalTeacher) teachClass() {}

var teacher *Teacher

// UnlinkedNames mentions Teacher, fooBar, and HTTP. // want "potential reference" "potential reference" "potential reference"
func UnlinkedNames() {}

// LowercaseNames mentions foobar, nil, true, int, and string.
func LowercaseNames() {}

// UnknownNames mentions MissingTeacher and unknownPackage.Widget.
func UnknownNames() {}

// SentenceStart shows the same rule after punctuation.
// Teacher is a known type. // want "potential reference"
// Returns is ordinary prose.
func SentenceStart() {}

// QualifiedNames mentions Teacher.Name and Teacher.Teach. // want "potential reference" "potential reference"
func QualifiedNames() {}

// ImportedNames mentions output.Println and json.Decoder.Decode. // want "potential reference" "potential reference"
// It also mentions encoding/json.Decoder and output.Missing. // want "potential reference"
func ImportedNames() {}

// InternalMembers mentions internalTeacher.fooBar and internalTeacher.teachClass. // want "potential reference" "potential reference"
func InternalMembers() {}

// ExistingReferences uses [Teacher], [fooBar], and [internalTeacher.fooBar].
// It also uses [internalTeacher.teachClass], [output.Println], and [Teacher.Teach].
func ExistingReferences() {}

// ReferenceContexts skips code blocks, URLs, and named links.
// See https://example.com/Teacher and [Teacher guide].
//
//	Teacher and fooBar are code, not prose.
//
// [Teacher guide]: https://example.com/fooBar
//
//go:generate Teacher fooBar
func ReferenceContexts() {}

// ReferenceList includes prose in a list.
//
//   - The reference to Teacher. // want "potential reference"
func ReferenceList() {}

// A TeacherOption selects a teacher.
type TeacherOption int

// An InternalOption selects a teacher.
type InternalOption int

// The FinalOption selects a teacher.
type FinalOption int

// SelfReference returns SelfReference. // want "potential reference"
func SelfReference() {}

// want +2 "potential reference.*Teacher.Name" "potential reference.*Teacher.Teach"

// ReceiverReference mentions t.Name and t.Teach.
func (t *Teacher) ReceiverReference() {}

// want +2 "potential reference.*Teacher.Name" "potential reference.*encoding/json.Decoder.Decode"

// ParameterReference mentions input.Name and decoder.Decode.
func ParameterReference(input *Teacher, decoder *json.Decoder) {}

// want +2 "potential reference.*Teacher.Name"

// ResultReference mentions result.Name.
func ResultReference() (result *Teacher) { return nil }

// want +2 "potential reference.*Teacher.Name"

// VariableReference mentions teacher.Name.
func VariableReference() {}

// ShadowedReference refers to Teacher and output.Println as parameter names.
func ShadowedReference(Teacher string, output struct{ Println string }) {}

// BuiltinReference mentions err.Error without a package type to link to.
func BuiltinReference(err error) {}

// want +2 "potential reference.*internalTeacher.fooBar" "potential reference.*internalTeacher.teachClass"

// InternalReceiver mentions t.fooBar and t.teachClass.
func (t *internalTeacher) InternalReceiver() {}

// want +2 "potential reference.*lowercaseRecord.name"

// LowercaseMembers mentions t.name.
func LowercaseMembers(t *lowercaseRecord) {}

type lowercaseRecord struct{ name string }

type referenceFields struct {
	// Teacher is a field name. It refers to Teacher. // want "potential reference"
	Teacher *Teacher
}

type referenceMethods interface {
	// want +2 "potential reference.*Teacher.Name"

	// Process mentions input.Name.
	Process(input *Teacher)
}

// GenericReference refers to Teacher as a type parameter.
func GenericReference[Teacher any]() {}

// UnicodeReference mentions Résumé. // want "potential reference"
func UnicodeReference() {}

// want +4 "potential reference"
// want +4 "potential reference"

/*
BlockReferences mentions Teacher.
It also mentions fooBar.
*/
func BlockReferences() {}

func implementationReference() {
	// Teacher and fooBar occur in implementation comments.
}

// AliasReference refers to io.NewReader and reader.Reader. // want "potential reference" "potential reference"
// It does not interpret io.ReaderAt as a reference to the standard io package.
func AliasReference() {}

// PathReference refers to example.com/with-hyphen.Widget. // want "potential reference"
func PathReference() {}

// HostnameReference ignores unknown go-example.com/with-hyphen.Widget references.
func HostnameReference() {}

// want +2 "potential reference.*reader.ReadCloser.Close"

// AliasedParameterReference calls input.Close.
func AliasedParameterReference(input reader.ReadCloser) {}

// HyphenatedProse mentions a Teacher-shaped record. // want "potential reference"
func HyphenatedProse() {}

// GenericType stores a Teacher type parameter.
type GenericType[Teacher any] struct {
	// Value is a Teacher type parameter.
	Value Teacher
}

// GenericInterface accepts a Teacher type parameter.
type GenericInterface[Teacher any] interface {
	// Process accepts a Teacher type parameter.
	Process(Teacher)
}

type embeddedReferences struct {
	// Teacher holds the instructor.
	Teacher
}

type embeddedPointerReferences struct {
	// Teacher holds the instructor.
	*Teacher
}

// InternalLinks uses [fooBar], [foobar], [*internalTeacher], and [sample.fooBar].
// It also uses [internalTeacher.fooBar] and [internalTeacher.teachClass].
// Package links include [sample], [output], [os], and [example.com/with-hyphen].
func InternalLinks() {}

// MissingInternalLink uses [missingFoo]. // want "doc link '\\[missingFoo\\]' is not valid"
func MissingInternalLink() {}

// MissingInternalMember uses [internalTeacher.missingField]. // want "doc link '\\[internalTeacher.missingField\\]' is not valid"
func MissingInternalMember() {}

// MissingPrivateMember uses [Teacher.missingField]. // want "doc link '\\[Teacher.missingField\\]' is not valid"
func MissingPrivateMember() {}

// BracketedParameters uses [input], [input.fooBar], [Teacher], and [Element] as local names.
func BracketedParameters[Teacher, Element any](input *internalTeacher) {}

// AnonymousParameters uses [input.member] and [Element.Method].
func AnonymousParameters[Element interface{ Method() }](input struct{ member int }) {}

// ShadowedPackage uses [os.missingMember]. // want "doc link '\\[os.missingMember\\]' is not valid"
func ShadowedPackage(os *Teacher) {}

// FullPathInternal uses [sample.internalTeacher.fooBar].
func FullPathInternal() {}

// QualifiedTypeParameter uses [sample.Element]. // want "doc link '\\[sample.Element\\]' is not valid"
func QualifiedTypeParameter[Element any]() {}

// BracketedSyntax describes items[index] and Map[Key]value without doc links.
func BracketedSyntax() {}

// FullPathMissing uses [example.com/with-hyphen.missingPrivate]. // want "doc link '\\[example.com/with-hyphen.missingPrivate\\]' is not valid"
func FullPathMissing() {}

// FullPathMissingMember uses [example.com/with-hyphen.Widget.missingPrivate]. // want "doc link '\\[example.com/with-hyphen.Widget.missingPrivate\\]' is not valid"
func FullPathMissingMember() {}

// FullPathPrivateReceiver uses [example.com/with-hyphen.record.MissingMethod]. // want "doc link '\\[example.com/with-hyphen.record.MissingMethod\\]' is not valid"
func FullPathPrivateReceiver() {}

// InternalProseLink uses [manual].
//
// [manual]: https://example.com/manual
func InternalProseLink() {}

// InternalCodeBlock keeps example references unchanged.
//
//	[missingFoo] [internalTeacher.missingField]
func InternalCodeBlock() {}

// BuiltinLinks uses [string], [int], [nil], and [error].
func BuiltinLinks() {}
