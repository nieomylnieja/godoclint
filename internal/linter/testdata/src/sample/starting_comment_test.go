package sample

import gotest "testing"

// A test comment can describe behavior directly. // want "potential reference"
func TestComment(*gotest.T) {}

// A test comment can refer to [Missing]. // want "doc link '\\[Missing\\]' is not valid" "potential reference"
func TestCommentLink(*gotest.T) {}

// want +2 "comment should start with 'Testhelper'"

// This function is a helper.
func Testhelper(*gotest.T) {}

// This method is not a test. // want "comment should start with 'TestRecord'"
func (Record) TestRecord(*gotest.T) {}

// want +2 "comment should start with 'TestMain'"

// This function runs the test suite.
func TestMain(m *gotest.M) { m.Run() }
