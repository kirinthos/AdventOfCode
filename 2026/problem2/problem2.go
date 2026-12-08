package problem2

import (
	"aoc/tools"

	"fmt"
)

type Problem2 struct{}

var waypointMap = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func next(pos int, waypoint rune) int {
	base := pos % 6
	var v = 0
	if n, ok := waypointMap[waypoint]; ok {
		v = tools.Mod(n-base, 6)
		if v == 0 {
			v = 6
		}
		fmt.Printf("char: %c, pos: %d, base: %d, n: %d, v: %d\n", waypoint, pos, base, n, v)
	}
	return pos + v
}

// One implements [Solution].
func (p Problem2) One(input string) string {
	pos, n := 0, 0
	for _, c := range input {
		n = next(pos, c)
		fmt.Printf("At %d Move to %d\n", pos, n)
		pos = n
	}

	return fmt.Sprintf("%d", pos)
}

// Two implements [Solution].
func (p Problem2) Two(input string) string {
	pos, totalMoves := 0, 0
	moves := make(map[int]int, 6)
	for _, c := range input {
		if v, ok := waypointMap[c]; ok {
			moves[v] += 1
			totalMoves++
		}
	}

	fmt.Println(totalMoves)

	var base, n = 0, 0
	for totalMoves >= 0 {
		for i := 0; i < 6; i++ {
			base = tools.Mod(pos, 6)
			if i == 0 {
				n = base
			} else {
				n = tools.Mod(base-i, 6)
			}
			if moves[n] > 0 {
				if i == 0 {
					pos = pos + 6
				} else {
					pos = pos + tools.Mod(n-base, 6)
				}
				moves[n]--
				break
			}
		}

		totalMoves--
	}

	return fmt.Sprintf("%d", pos)
}
