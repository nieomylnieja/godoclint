package sample

import gotest "testing"

// A test comment can describe behavior directly.
func TestComment(*gotest.T) {}

// A test comment can refer to [Missing]. // want "doc link '\\[Missing\\]' is not valid"
func TestCommentLink(*gotest.T) {}

// This function is a helper. // want "comment should start with 'Testhelper'"
func Testhelper(*gotest.T) {}

// This method is not a test. // want "comment should start with 'TestRecord'"
func (Record) TestRecord(*gotest.T) {}

// This function runs the test suite. // want "comment should start with 'TestMain'"
func TestMain(m *gotest.M) { m.Run() }
