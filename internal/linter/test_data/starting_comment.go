package testdata

import "errors"

func Test_StartingComment_Func_NoComment() {}

// Test_StartingComment_Func_Ok is a test function for [Teacher].
func Test_StartingComment_Func_Ok() {}

// Test is a test function for [Teacher]. // want "comment should start with 'Test_StartingComment_Func_SingleLine'"
func Test_StartingComment_Func_SingleLine() {}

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
