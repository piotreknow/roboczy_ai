package dxf

import "math"

// Mat to macierz afiniczna 2D: x' = a*x + c*y + e, y' = b*x + d*y + f.
type Mat struct{ a, b, c, d, e, f float64 }

var MatIdent = Mat{1, 0, 0, 1, 0, 0}

func MatTranslate(x, y float64) Mat { return Mat{1, 0, 0, 1, x, y} }

func MatScale(sx, sy float64) Mat { return Mat{sx, 0, 0, sy, 0, 0} }

func MatRotate(rad float64) Mat {
	ca, sa := math.Cos(rad), math.Sin(rad)
	return Mat{ca, sa, -sa, ca, 0, 0}
}

func (m Mat) Apply(p Vec) Vec {
	return Vec{m.a*p.X + m.c*p.Y + m.e, m.b*p.X + m.d*p.Y + m.f}
}

func (m Mat) Scale() float64 {
	sx := math.Hypot(m.a, m.b)
	sy := math.Hypot(m.c, m.d)
	s := (sx + sy) / 2
	if math.IsNaN(s) || math.IsInf(s, 0) || s == 0 {
		return 1
	}
	return s
}

// Mul zwraca macierz, która najpierw aplikuje o, potem m:
// (m.Mul(o)).Apply(p) == m.Apply(o.Apply(p)).
func (m Mat) Mul(o Mat) Mat {
	return Mat{
		a: m.a*o.a + m.c*o.b,
		b: m.b*o.a + m.d*o.b,
		c: m.a*o.c + m.c*o.d,
		d: m.b*o.c + m.d*o.d,
		e: m.a*o.e + m.c*o.f + m.e,
		f: m.b*o.e + m.d*o.f + m.f,
	}
}
