package sample

// Bare links to two URLs with a common prefix. // want +1 `doc URL "http://[^"/]+/missing" returned HTTP 404`
// See http://link-test.invalid/missing and http://link-test.invalid/missing-extra.
func Bare() {}

// want +6 `doc URL "http://[^"/]+/redirect" returned HTTP 410`
// want +7 "reference link definition.*Unused.*is not used"

/*
Reference links to [Guide] twice. See [Guide]: it is an old guide.

[Guide]: http://link-test.invalid/redirect?token=example

[Unused]: http://link-test.invalid/unused
*/
func Reference() {}

// Other links to http://link-test.invalid/found, http://link-test.invalid/restricted,
// http://link-test.invalid/limited, http://link-test.invalid/unavailable,
// http://link-test.invalid/bad-redirect, and ftp://example.com/guide.
//
//	fmt.Println("http://link-test.invalid/in-code-block")
func Other() {
	// http://link-test.invalid/in-function-body
}
