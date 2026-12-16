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
	return validate(pattern, barcode[:len(pattern)])
}

func validate(pattern string, barcode string) bool {
	//fmt.Printf("\nValidating pattern %s against barcode %s\n", pattern, barcode)
	l := len(pattern)
	pi := 0
	// note: only works on ascii
	for bari := 0; bari < len(barcode); bari++ {
		if barcode[bari] != '?' && barcode[bari] != pattern[pi] {
			return false
		}
		pi = tools.Mod(pi+1, l)
	}
	//fmt.Printf("Pattern found [%s] for barcode [%s]\n", pattern, barcode)
	return true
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

	P:
		for i := 0; i < len(line); i++ {
			for _, p := range patterns {
				if validate(p, line) {
					total += len(p)
					break P
				}
			}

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

func validateQuestion(pattern string, segment string) bool {
	//fmt.Printf("Validating %s against %s\n", pattern, segment)
	for i := 0; i < len(segment); i++ {
		p, s := pattern[i], segment[i]
		if p != '?' && s != '?' && p != s {
			return false
		}
	}
	return true
}

// Two implements [Solution].
func (p Problem4) Two(input string) string {
	barcode := strings.Join(parseDay(input), "")
	lb := len(barcode)

P:
	for i := 1; i < lb; i++ {
		p := barcode[:i]
		for segmentIndex := i; segmentIndex <= len(barcode); segmentIndex += i {
			e := segmentIndex + i
			if e >= lb {
				e = lb
			}
			if !validateQuestion(p, barcode[segmentIndex:e]) {
				continue P
			}
		}
		return fmt.Sprintf("%d", i)
	}

	return "Fail."
}
