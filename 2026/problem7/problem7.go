package problem7

import (
	"aoc/tools"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type Problem7 struct{}

type resolver interface {
	Resolve(*map[string]resolver) tools.Point
}

type atResolver struct {
	id  string
	pos tools.Point
}

func (r atResolver) Resolve(m *map[string]resolver) tools.Point {
	return r.pos
}

type betweenResolver struct {
	id     string
	first  string
	second string
}

func (r betweenResolver) Resolve(m *map[string]resolver) tools.Point {
	far, _ := (*m)[r.second]
	near, _ := (*m)[r.first]
	farpt := far.Resolve(m)
	nearpt := near.Resolve(m)
	d := farpt.Difference(&nearpt)
	d.X = d.X / 2
	d.Y = d.Y / 2
	return nearpt.Add(&d)
}

type fromResolver struct {
	id       string
	from     string
	distance tools.Point
}

func (r fromResolver) Resolve(m *map[string]resolver) tools.Point {
	from, _ := (*m)[r.from]
	frompt := from.Resolve(m)
	return frompt.Add(&r.distance)
}

func parseDay(input string) map[string]resolver {
	atRegex := regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
	betweenRegex := regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)
	fromRegex := regexp.MustCompile(`(\w+) is ([+-]?\d+),([+-]?\d+) from (\w+)`)

	idCounts := make(map[string]int)

	var resolvers = make(map[string]resolver)
	for line := range strings.Lines(input) {
		if atMatch := atRegex.FindStringSubmatch(line); atMatch != nil {
			x, _ := strconv.Atoi(atMatch[2])
			y, _ := strconv.Atoi(atMatch[3])
			id := atMatch[1]
			idCounts[id] += 1
			resolvers[id] = atResolver{
				id:  id,
				pos: tools.Point{X: x, Y: y},
			}
		} else if betweenMatch := betweenRegex.FindStringSubmatch(line); betweenMatch != nil {
			id := betweenMatch[1]
			idCounts[id] += 1
			resolvers[id] = betweenResolver{
				id:     id,
				first:  betweenMatch[2],
				second: betweenMatch[3],
			}
		} else if fromMatch := fromRegex.FindStringSubmatch(line); fromMatch != nil {
			id := fromMatch[1]
			idCounts[id] += 1
			x, _ := strconv.Atoi(fromMatch[2])
			y, _ := strconv.Atoi(fromMatch[3])
			resolvers[id] = fromResolver{
				id:       id,
				distance: tools.Point{X: x, Y: y},
				from:     fromMatch[4],
			}
		}
	}

	for k, v := range idCounts {
		if v > 1 {
			fmt.Printf("%s: %d\n", k, v)
		}
	}

	return resolvers
}

// One implements [tools.Solution].
func (p Problem7) One(input string) string {
	resolvers := parseDay(input)

	shovel, _ := resolvers["SHOVEL"]
	pt := shovel.Resolve(&resolvers)

	return fmt.Sprintf("%v", pt)
}

// Two implements [tools.Solution].
func (p Problem7) Two(input string) string {
	resolvers := parseDay(input)

	fmt.Println(resolvers["SHOVEL"])

	// hmm for this one, I think we need to reverse-traverse from the tail end of the graph
	// so we find the

	return "Implementing..."
}
