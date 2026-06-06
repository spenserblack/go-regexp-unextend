# unextend

[![CI](https://github.com/spenserblack/go-regexp-unextend/actions/workflows/ci.yml/badge.svg)](https://github.com/spenserblack/go-regexp-unextend/actions/workflows/ci.yml)

## Description

Go currently does not support the [`x` flag][x-flag], which enables extended syntax.
This package helps clean up a string that contains extended regular expression syntax,
so that it is safe to compile with the `regexp` utilities.

## Example

Given the following regular expression with extended syntax:

```regex
^
# Optional protocol
(https?://)?
# Domain
[\w\d]+(\.[\w\d]+)+
```

`Unextend` will convert it into a pattern string that can be compiled and produce the
expected result.

```go
import unextend "github.com/spenserblack/go-regexp-unextend"

rawPattern := unextend.Unextend(extended) // "^(https?://)?[\w\d]+(\.[\w\d]+)+"
pattern := regexp.MustCompile(rawPattern)
```

[x-flag]: https://perldoc.perl.org/perlre#/x-and-/xx
