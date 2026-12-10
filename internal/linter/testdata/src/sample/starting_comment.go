// cspell:words Résumé

package sample

import (
	"errors"
	"testing"
)

func Test_StartingComment_Func_NoComment() {}

// Test_StartingComment_Func_Ok is a test function for [Teacher].
func Test_StartingComment_Func_Ok() {}

// Test is a test function for [Teacher]. // want "comment should start with 'Test_StartingComment_Func_SingleLine'"
func Test_StartingComment_Func_SingleLine() {}

// This function is in a regular source file. // want "comment should start with 'TestRegularSource'"
func TestRegularSource(*testing.T) {}

/*
Test is a test function for [Teacher]. // want "comment should start with 'Test_StartingComment_Multiline_1'"
*/
func Test_StartingComment_Multiline_1() {}

/* Test is a test function for [Teacher]. // want "comment should start with 'Test_StartingComment_Multiline_2'"*/
func Test_StartingComment_Multiline_2() {}

/*Test is a test function for [Teacher]. // want "comment should start with 'Test_StartingComment_Multiline_3'"*/
func Test_StartingComment_Multiline_3() {}

// Test_Var_Ok is a test error.
var Test_Var_Ok = errors.New("test error")

// Test is a test error. // want "comment should start with 'Test_Var_SingleLine'"
var Test_Var_SingleLine = errors.New("test error")

// Incorrect describes the record. // want "comment should start with 'Record'"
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

// Incorrect describes the constant. // want "comment should start with 'Capacity'"
const Capacity = 2

// The grouped declarations share a comment.
var (
	// Incorrect describes the entry. // want "comment should start with 'Value'"
	Value = 1
	// Other is the second value.
	Other = 2
)

type (
	// Incorrect describes a grouped type. // want "comment should start with 'Entry'"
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

// SettingOther describes the setting. // want "comment should start with 'Setting'"
func Setting() {}

// This comment is attached to an unexported function.
func configure() {
	// This comment is inside the function.
	type Temporary int
	_ = Temporary(0)
}
