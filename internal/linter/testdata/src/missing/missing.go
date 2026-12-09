// Package missing tests links to identifiers outside the package.
package missing

import output "fmt"

// Print mentions [Teacher]. // want "doc link '\\[Teacher\\]' is not valid"
func Print() { output.Println("test") }
