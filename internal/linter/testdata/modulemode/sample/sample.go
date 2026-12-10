package sample

// ModuleLink uses [example.invalid/dep.Value].
func ModuleLink() {}

// MissingModuleLink uses [example.invalid/dep.Missing]. // want "doc link '\\[example.invalid/dep.Missing\\]' is not valid"
func MissingModuleLink() {}
