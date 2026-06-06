package unextend_test

import (
	"fmt"
	"regexp"

	unextend "github.com/spenserblack/go-regexp-unextend"
)

func ExampleUnextend() {
	expr := `# This is a regular expression with the extended syntax
# This expression matches a few common names for numbers, or a number written as digits

# names
one|two|three|
# digits
\d+`
	pattern := regexp.MustCompile(unextend.Unextend(expr))
	numbers := []string{"one", "two", "three", "four", "5"}

	for _, number := range numbers {
		matches := pattern.MatchString(number)
		fmt.Println(number, "matches:", matches)
	}
	// Output:
	// one matches: true
	// two matches: true
	// three matches: true
	// four matches: false
	// 5 matches: true
}
