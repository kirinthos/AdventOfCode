package problem4

import (
	"aoc/tools"
	"fmt"
	"strings"
)

type Problem4 struct{}

var choices = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func parseDay(input string) []string {
	var l []string
	for line := range strings.Lines(input) {
		l = append(l, strings.TrimRight(line, "\n\r"))
	}

	return l
}

func validStart(pattern string, barcode string) bool {
	return strings.HasPrefix(barcode, pattern)
}

func validate(pattern string, barcode string) bool {
	l, start, end := len(pattern), 0, len(pattern)
	// note: only works on ascii
	for end <= len(barcode) {
		if barcode[start:end] != pattern {
			return false
		}
		start += l
		end += l
	}
	return start == len(barcode)
}

// One implements [Solution].
func (p Problem4) One(input string) string {
	barcodes := parseDay(input)

	var total int = 0

	for _, line := range barcodes {
		var patterns []string
		if line[0] == '?' {
			patterns = tools.Map(choices, func(r rune) string { return string(r) })
		} else {
			patterns = []string{string(line[0])}
		}

		for i := 1; i < len(line); i++ {
			// extend each pattern with every potential choice
			// filter out those that are invalid
			// examine if it solves the entire barcode, if so add len to total and break
			patterns = tools.FlatMap(patterns, func(item string) []string {
				var more []string
				for _, c := range choices {
					s := item + string(c)
					if validStart(s, line) {
						more = append(more, s)
					}
				}
				return more
			})

		}
	}

	return fmt.Sprintf("%d", total)
}

// Two implements [Solution].
func (p Problem4) Two(string) string {
	panic("unimplemented")
}
