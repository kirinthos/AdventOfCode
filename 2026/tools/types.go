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

func (p *Point) Scale(k int) Point {
	return Point{X: p.X * k, Y: p.Y * k}
}

func (p *Point) Opposite() Point {
	return p.Scale(-1)
}

var Directions = []Point{
	Point{X: 1, Y: 0},
	Point{X: 0, Y: 1},
	Point{X: -1, Y: 0},
	Point{X: 0, Y: -1},
}

type AffineMatrix struct {
	A, B, Tx int
	C, D, Ty int
}

func det3(a1, a2, a3, b1, b2, b3, c1, c2, c3 int) int {
	return a1*(b2*c3-b3*c2) - b1*(a2*c3-a3*c2) + c1*(a2*b3-a3*b2)
}

func SolveIntAffine(src, dst [3]Point) (AffineMatrix, bool) {
	x1, y1 := src[0].X, src[0].Y
	x2, y2 := src[1].X, src[1].Y
	x3, y3 := src[2].X, src[2].Y

	u1, v1 := dst[0].X, dst[0].Y
	u2, v2 := dst[1].X, dst[1].Y
	u3, v3 := dst[2].X, dst[2].Y

	delta := det3(x1, x2, x3, y1, y2, y3, 1, 1, 1)
	if delta == 0 {
		return AffineMatrix{}, false // Collinear points
	}

	na := det3(u1, u2, u3, y1, y2, y3, 1, 1, 1)
	nb := det3(x1, x2, x3, u1, u2, u3, 1, 1, 1)
	ntx := det3(x1, x2, x3, y1, y2, y3, u1, u2, u3)

	nc := det3(v1, v2, v3, y1, y2, y3, 1, 1, 1)
	nd := det3(x1, x2, x3, v1, v2, v3, 1, 1, 1)
	nty := det3(x1, x2, x3, y1, y2, y3, v1, v2, v3)

	// Verify exact integer division
	if na%delta != 0 || nb%delta != 0 || ntx%delta != 0 ||
		nc%delta != 0 || nd%delta != 0 || nty%delta != 0 {
		return AffineMatrix{}, false
	}

	return AffineMatrix{
		A: na / delta, B: nb / delta, Tx: ntx / delta,
		C: nc / delta, D: nd / delta, Ty: nty / delta,
	}, true
}

func (m AffineMatrix) Apply(p Point) Point {
	return Point{
		X: m.A*p.X + m.B*p.Y + m.Tx,
		Y: m.C*p.X + m.D*p.Y + m.Ty,
	}
}
