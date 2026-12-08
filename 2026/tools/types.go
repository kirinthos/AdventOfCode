package tools

type Point struct {
	X int
	Y int
}

func (p *Point) Difference(p2 *Point) Point {
	return Point{
		p.X - p2.X,
		p.Y - p2.Y,
	}
}

func (p *Point) Add(p2 *Point) Point {
	return Point{
		p.X + p2.X,
		p.Y + p2.Y,
	}
}
