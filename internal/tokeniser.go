package internal

import (
	"iter"
	"strings"
	"unicode"
)

func Lex(contents []rune) iter.Seq[string] {
	return func(yield func(string) bool) {
		for i := 0; i < len(contents); {
			var match func(rune) bool

			switch {
			case unicode.IsLetter(contents[i]):
				match = unicode.IsLetter
			case unicode.IsNumber(contents[i]):
				match = unicode.IsNumber
			default:
				i++
				continue
			}

			start := i
			for i < len(contents) && match(contents[i]) {
				i++
			}

			if !yield(strings.ToLower(string(contents[start:i]))) {
				return
			}
		}
	}
}
