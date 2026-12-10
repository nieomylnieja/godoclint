package sample

// StandardLinks uses [os], [os.Open], [net/http.Client], and [net/http.Client.Do].
func StandardLinks() {}

// MissingStandard uses [os.Missing]. // want "doc link '\\[os.Missing\\]' is not valid"
func MissingStandard() {}

// MissingStandardMember uses [net/http.Client.Missing]. // want "doc link '\\[net/http.Client.Missing\\]' is not valid"
func MissingStandardMember() {}

// ModuleLinks uses [example.com/docs/target], [example.com/docs/target.Widget],
// [example.com/docs/target.Widget.Work], [example.com/docs/target.Widget.privateField],
// [example.com/docs/target.privateFunc], and [example.com/docs/target.privateWidget.Work].
func ModuleLinks() {}

// MissingModuleSymbol uses [example.com/docs/target.Missing]. // want "doc link '\\[example.com/docs/target.Missing\\]' is not valid"
func MissingModuleSymbol() {}

// AmbiguousPackagePath uses [example.com/docs/target.Thing]. // want "doc link '\\[example.com/docs/target.Thing\\]' is not valid"
func AmbiguousPackagePath() {}

// MissingModuleMember uses [example.com/docs/target.Widget.missingField]. // want "doc link '\\[example.com/docs/target.Widget.missingField\\]' is not valid"
func MissingModuleMember() {}

// UnavailablePackage uses [example.invalid/absent.Widget]. // want "cannot validate doc link '\\[example.invalid/absent.Widget\\]'"
//
//	[example.invalid/absent.Widget]
func UnavailablePackage() {}

// UnusualImportPath uses [9fans.net/go/draw.Missing]. // want "cannot validate doc link '\\[9fans.net/go/draw.Missing\\]'"
func UnusualImportPath() {}

// SourceFileCollision uses [example.com/local.go.Missing]. // want "cannot validate doc link '\\[example.com/local.go.Missing\\]': package path.*names a local source file"
func SourceFileCollision() {}

// BrokenPackage uses [example.com/docs/broken.Value]. // want "cannot validate doc link '\\[example.com/docs/broken.Value\\]'"
func BrokenPackage() {}

// ExemptLinks uses [manual].
//
//	[example.invalid/code.Widget]
//
// [manual]: https://example.invalid/absent.Widget
func ExemptLinks() {}
