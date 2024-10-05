package pkg

import "github.com/nieomylnieja/go-doc-lint/internal"

func Demo() string {
	return "this is just a " + internal.GetDemo()
}
