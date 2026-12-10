// cspell:words Résumé

package sample

import (
	"errors"
	"testing"
)

func Test_StartingComment_Func_NoComment() {}

// Test_StartingComment_Func_Ok is a test function for [Teacher].
func Test_StartingComment_Func_Ok() {}

// want +2 "comment should start with 'Test_StartingComment_Func_SingleLine'"

// Test is a test function for [Teacher].
func Test_StartingComment_Func_SingleLine() {}

// want +2 "comment should start with 'TestRegularSource'"

// This function is in a regular source file.
func TestRegularSource(*testing.T) {}

// want +2 "comment should start with 'Test_StartingComment_Multiline_1'"

/*
Test is a test function for [Teacher].
*/
func Test_StartingComment_Multiline_1() {}

// want +2 "comment should start with 'Test_StartingComment_Multiline_2'"

/* Test is a test function for [Teacher]. */
func Test_StartingComment_Multiline_2() {}

// want +2 "comment should start with 'Test_StartingComment_Multiline_3'"

/*Test is a test function for [Teacher].*/
func Test_StartingComment_Multiline_3() {}

// Test_Var_Ok is a test error.
var Test_Var_Ok = errors.New("test error")

// want +2 "comment should start with 'Test_Var_SingleLine'"

// Test is a test error.
var Test_Var_SingleLine = errors.New("test error")

// want +2 "comment should start with 'Record'"

// Incorrect describes the record.
type Record struct{}

// Incorrect describes the method. // want "comment should start with 'Open'"
func (*Record) Open() {}

// Readable describes records that can be read.
type Readable interface {
	// Incorrect describes the interface method. // want "comment should start with 'Read'"
	Read()
}

var handler interface {
	// Incorrect describes the handler method. // want "comment should start with 'Handle'"
	Handle()
}

// Limit
const Limit = 1

// want +2 "comment should start with 'Capacity'"

// Incorrect describes the constant.
const Capacity = 2

// The grouped declarations share a comment.
var (
	// want +2 "comment should start with 'Value'"

	// Incorrect describes the entry.
	Value = 1
	// Other is the second value.
	Other = 2
)

type (
	// want +2 "comment should start with 'Entry'"

	// Incorrect describes a grouped type.
	Entry int
)

// Both names share a comment.
var First, Second = 1, 2

// The [Settings] type lists the settings.
type Settings struct{}

// An Option supplies a setting.
type Option int

// A is a name that also happens to be an article.
type A int

// Résumé summarizes the settings.
func Résumé() {}

// want +2 "comment should start with 'Setting'"

// SettingOther describes the setting.
func Setting() {}

// This comment is attached to an unexported function.
func configure() {
	// This comment is inside the function.
	type Temporary int
	_ = Temporary(0)
}
