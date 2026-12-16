package problem6

import (
	"aoc/tools"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type Problem6 struct{}

func parseDay(input string) map[int][]int {
	var lights map[int][]int = make(map[int][]int)
	for line := range strings.Lines(input) {
		if line == "\n" {
			break
		}

		s := strings.SplitN(line, "-", 2)
		first, remainder := s[0], s[1]

		l, _ := strconv.Atoi(first)

		for _, v := range strings.Split(remainder, ",") {
			if light, err := strconv.Atoi(strings.Trim(v, " \n")); err == nil {
				lights[l] = append(lights[l], light)
				lights[light] = append(lights[light], l)
			}
		}
	}

	return lights
}

func findNConnections(mp *map[int][]int, k int, n int, placed *map[int]tools.Point) int {
	m := *mp
	conns, ok := m[k]
	if !ok {
		panic("Key does not exist in map")
	}

	for _, v := range conns {
		vconns, ok := m[v]
		if !ok {
			panic("Connecting key does not exist in map")
		}

		if _, ok := (*placed)[v]; ok {
			continue
		}

		if len(vconns) == n {
			return v
		}
	}

	return -1
}

func intersection(v1 []int, v2 []int, placed *map[int]tools.Point) int {
	for _, v := range v1 {
		_, ok := (*placed)[v]
		if !ok && slices.Contains(v2, v) {
			return v
		}
	}
	return -1
}

// One implements [tools.Solution].
func (p Problem6) One(input string) string {
	connections := parseDay(input)
	l := int(math.Sqrt(float64(len(connections))))
	h := l / 2

	grid := make([][]int, l)
	for i := 0; i < l; i++ {
		grid[i] = make([]int, l)
	}

	// find the first corner
	// step through each choice and build out the grid
	// return the center of the grid
	var value int
	for k, v := range connections {
		if len(v) == 2 {
			value = k
			break
		}
	}

	// do we need to do walls first and then the center bits?
	// subtract the four corners getting double-placed
	toPlace := l*4 - 4
	pos := tools.Point{X: 0, Y: 0}
	dir := 0
	placed := make(map[int]tools.Point)

	for toPlace > 0 {
		grid[pos.Y][pos.X] = value
		placed[value] = pos
		toPlace--

		pos = pos.Add(&tools.Directions[dir])

		nextValue := findNConnections(&connections, value, 2, &placed)
		if nextValue < 0 {
			nextValue = findNConnections(&connections, value, 3, &placed)
		} else {
			dir = tools.Mod(dir+1, 4)
		}
		value = nextValue
	}

	// now place center bits, row by row
	pos = tools.Point{X: 1, Y: 1}
	dir = 0
	for len(placed) < len(connections) {
		// find a value whose connections include the value in the opposite Directions
		// and in the "previous direction" in the list of directions
		opp := tools.Directions[dir].Opposite()
		prevone := pos.Add(&opp)
		prevtwo := pos.Add(&tools.Directions[tools.Mod(dir-1, 4)])

		// find the element in both lists
		value := intersection(connections[grid[prevone.Y][prevone.X]], connections[grid[prevtwo.Y][prevtwo.X]], &placed)
		grid[pos.Y][pos.X] = value
		placed[value] = pos

		nextpos := pos.Add(&tools.Directions[dir])
		nextvalue := grid[nextpos.Y][nextpos.X]
		if nextvalue != 0 {
			dir = tools.Mod(dir+1, 4)
			nextpos = pos.Add(&tools.Directions[dir])
		}
		pos = nextpos
	}

	v := grid[h][h]
	return fmt.Sprintf("%d", v)
}

// Two implements [tools.Solution].
func (p Problem6) Two(input string) string {
	connections := parseDay(input)
	l := int(math.Sqrt(float64(len(connections))))

	grid := make([][]int, l)
	for i := 0; i < l; i++ {
		grid[i] = make([]int, l)
	}

	// find the first corner
	// step through each choice and build out the grid
	// return the center of the grid
	var value int
	for k, v := range connections {
		if len(v) == 2 {
			value = k
			break
		}
	}

	// do we need to do walls first and then the center bits?
	// subtract the four corners getting double-placed
	toPlace := l*4 - 4
	pos := tools.Point{X: 0, Y: 0}
	dir := 0
	placed := make(map[int]tools.Point)

	for toPlace > 0 {
		grid[pos.Y][pos.X] = value
		placed[value] = pos
		toPlace--

		pos = pos.Add(&tools.Directions[dir])

		nextValue := findNConnections(&connections, value, 2, &placed)
		if nextValue < 0 {
			nextValue = findNConnections(&connections, value, 3, &placed)
		} else {
			dir = tools.Mod(dir+1, 4)
		}
		value = nextValue
	}

	// now place center bits, row by row
	pos = tools.Point{X: 1, Y: 1}
	dir = 0
	for len(placed) < len(connections) {
		// find a value whose connections include the value in the opposite Directions
		// and in the "previous direction" in the list of directions
		opp := tools.Directions[dir].Opposite()
		prevone := pos.Add(&opp)
		prevtwo := pos.Add(&tools.Directions[tools.Mod(dir-1, 4)])

		// find the element in both lists
		value := intersection(connections[grid[prevone.Y][prevone.X]], connections[grid[prevtwo.Y][prevtwo.X]], &placed)
		grid[pos.Y][pos.X] = value
		placed[value] = pos

		nextpos := pos.Add(&tools.Directions[dir])
		nextvalue := grid[nextpos.Y][nextpos.X]
		if nextvalue == 1 || nextvalue == 2 || nextvalue == 3 {
			nextpos = nextpos.Add(&tools.Directions[dir])
		} else if nextvalue != 0 {
			dir = tools.Mod(dir+1, 4)
			nextpos = pos.Add(&tools.Directions[dir])
		}
		pos = nextpos
	}

	// Now that we have the grid, we need to find the locations of these three points
	// count the grid distance between them and then scale up the position of everyone
	p1, _ := placed[1]
	p2, _ := placed[2]
	p3, _ := placed[3]

	coord1 := tools.Point{X: 47, Y: 30}
	coord2 := tools.Point{X: 29, Y: 59}
	coord3 := tools.Point{X: 56, Y: 35}

	mat, _ := tools.SolveIntAffine([3]tools.Point{p1, p2, p3}, [3]tools.Point{coord1, coord2, coord3})

	p2026, _ := placed[2026]
	pfinal := mat.Apply(p2026)
	return fmt.Sprintf("%v", pfinal)
}

var p tools.Solution = Problem6{}
