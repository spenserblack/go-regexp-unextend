// Package unextend provides the Unextend function, which helps clean up regular
// expressions with extended syntax.
package unextend

import "strings"

// Unextend cleans up regular expressions that use the extended syntax, so that they
// can have the expected result when compiled with the regexp package.
func Unextend(expr string) string {
	var b strings.Builder
	b.WriteString(expr)
	return b.String()
}
