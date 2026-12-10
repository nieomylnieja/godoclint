package sample

// VendorLink uses [example.invalid/vendored.Record].
func VendorLink() {}

// MissingVendorLink uses [example.invalid/vendored.Missing]. // want "doc link '\\[example.invalid/vendored.Missing\\]' is not valid"
func MissingVendorLink() {}
