package problem3

import (
	"fmt"
	"strings"

	"aoc/tools"
)

type Problem3 struct{}

func parseDay(input string) [][]int {
	w := strings.IndexByte(input, '\n')
	h := len(input)/w - 1
	y := 0
	matrix := make([][]int, h)

	for line := range strings.Lines(input) {
		matrix[y] = make([]int, w)
		for x, r := range line {
			if r == '#' {
				matrix[y][x] = 1
			}
		}
		y++
	}

	return matrix
}

func pointInPointMap(pointMap *map[int]map[int]struct{}, pos tools.Point) bool {
	row, foundy := (*pointMap)[pos.Y]
	if !foundy {
		return false
	}

	_, foundx := row[pos.X]
	return foundx && foundy
}

// One implements [Solution].
func (p Problem3) One(input string) string {
	matrix := parseDay(input)
	pointMap := make(map[int]map[int]struct{}, len(matrix))
	width := len(matrix[0])
	totalSquares := 0

	for y, row := range matrix {
		for x, col := range row {
			if col == 1 {
				if l, ok := pointMap[y]; ok {
					l[x] = struct{}{}
				} else {
					pointMap[y] = map[int]struct{}{x: struct{}{}}
				}
			}
		}
	}

	for y, row := range pointMap {
		for x, _ := range row {
			for x2 := x + 1; x2 < width; x2++ {
				if _, exists := row[x2]; !exists {
					continue
				}

				d := x2 - x
				if nextRow, ok := pointMap[y+d]; ok {
					_, foundx := nextRow[x]
					_, foundx2 := nextRow[x2]
					if foundx && foundx2 {
						totalSquares++
					}
				}
			}
		}
	}

	return fmt.Sprintf("%d", totalSquares)
}

// Two implements [Solution].
func (p Problem3) Two(input string) string {
	matrix := parseDay(input)
	gridsize := tools.Point{X: len(matrix[0]), Y: len(matrix)}
	pointMap := make(map[int]map[int]struct{}, len(matrix))
	totalSquares := 0

	for y, row := range matrix {
		for x, col := range row {
			if col == 1 {
				if l, ok := pointMap[y]; ok {
					l[x] = struct{}{}
				} else {
					pointMap[y] = map[int]struct{}{x: struct{}{}}
				}
			}
		}
	}

	// Okay, so if we essentially grab all points to the right and down, but not to the vertical
	// Then we test for the existing of all of the other points using manhattan distance
	for y, row := range pointMap {
		for x, _ := range row {
			p := tools.Point{X: x, Y: y}
			for _, next := range getPossibleCorners(&pointMap, gridsize, p) {
				if checkLastCorners(&pointMap, p, next) {
					totalSquares++
				}
			}
		}
	}

	return fmt.Sprintf("%d", totalSquares)
}

// Return the next corner, clockwise to the right that is possible
func getPossibleCorners(pointMap *map[int]map[int]struct{}, gridsize tools.Point, pos tools.Point) []tools.Point {
	points := make([]tools.Point, 0)

	for y := pos.Y; y < gridsize.Y; y++ {
		for x := pos.X + 1; x < gridsize.X; x++ {
			p := tools.Point{X: x, Y: y}
			if pointInPointMap(pointMap, p) {
				points = append(points, p)
			}
		}
	}

	return points
}

func checkLastCorners(pointMap *map[int]map[int]struct{}, pos tools.Point, next tools.Point) bool {
	// get the movement difference
	// invert the Y distance, and swap x and y, and check
	// invert the X distance, and swap x and y, and check corner against prior corner
	diff := next.Difference(&pos)
	diff.Y = -1 * diff.Y

	one := next.Add(&tools.Point{X: diff.Y, Y: diff.X})
	if !pointInPointMap(pointMap, one) {
		return false
	}

	diff.X = -1 * diff.X
	two := one.Add(&diff)
	if !pointInPointMap(pointMap, two) {
		return false
	}

	return true
}
