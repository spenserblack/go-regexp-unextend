// Package unextend provides the Unextend function, which helps clean up regular
// expressions with extended syntax.
package unextend

import (
	"iter"
	"strings"
	"unicode"
)

// Unextend cleans up regular expressions that use the extended syntax, so that they
// can have the expected result when compiled with the regexp package.
func Unextend(expr string) string {
	var b strings.Builder
	inBrackets := false
	isEscaped := false
	next, stop := iter.Pull(runeIter(expr))
	defer stop()

	for {
		r, ok := next()
		if !ok {
			break
		}
		if !isEscaped && !inBrackets {
			// NOTE Skip unescaped whitespace
			if unicode.IsSpace(r) {
				continue
			}

			// NOTE Skip unescaped comments
			if r == '#' {
				consumeUntil(next, '\n')
				continue
			}
		}
		inBrackets = r == '[' || (inBrackets && (isEscaped || r != ']'))
		isEscaped = r == '\\'
		b.WriteRune(r)
	}

	return b.String()
}

// runeIter creates an iter.Seq from a string.
func runeIter(s string) iter.Seq[rune] {
	return func(yield func(rune) bool) {
		for _, r := range s {
			if !yield(r) {
				return
			}
		}
	}
}

// consumeUntil consumes a pull iterator until a certain value, or the end of the iterator.
func consumeUntil[T comparable](next func() (T, bool), until T) {
	for {
		got, ok := next()
		if !ok || got == until {
			return
		}
	}
}
