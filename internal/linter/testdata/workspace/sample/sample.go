package sample

// LocalLink uses [example.com/workspace/target.Widget].
func LocalLink() {}

// MissingLocalLink uses [example.com/workspace/target.Missing]. // want "doc link '\\[example.com/workspace/target.Missing\\]' is not valid"
func MissingLocalLink() {}

// MissingChecksum uses [golang.org/x/mod/semver.IsValid]. // want "cannot validate doc link '\\[golang.org/x/mod/semver.IsValid\\]'"
func MissingChecksum() {}
