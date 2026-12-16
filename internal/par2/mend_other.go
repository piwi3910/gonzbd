//go:build !unix

package par2

import "os"

// openMend is never in place where links cannot be told apart.
func openMend(string) *os.File { return nil }
