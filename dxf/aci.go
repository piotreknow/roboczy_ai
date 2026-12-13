package dxf

import "math"

// ColorACI zwraca przybliżony kolor RGB dla indeksu AutoCAD Color Index (1–255).
// Paleta dla indeksów 10–249 jest odtworzona wzorowo (24 odcienie × 10 poziomów),
// więc może się nieznacznie różnić od pełnej tabeli AutoCAD-a.
func ColorACI(i int) Color {
	switch {
	case i <= 0:
		return Color{0, 0, 0}
	case i == 7:
		return Color{255, 255, 255}
	case i == 8:
		return Color{128, 128, 128}
	case i == 9:
		return Color{192, 192, 192}
	case i < 10:
		base := [9]Color{
			{255, 0, 0},
			{255, 255, 0},
			{0, 255, 0},
			{0, 255, 255},
			{0, 0, 255},
			{255, 0, 255},
			{255, 255, 255},
			{128, 128, 128},
			{192, 192, 192},
		}
		return base[i-1]
	case i >= 250:
		g := [6]uint8{40, 80, 120, 160, 200, 240}
		return Color{g[i-250], g[i-250], g[i-250]}
	}
	k := i - 10
	hue := float64(k/10) * 15.0
	j := k % 10
	var sat, val float64
	if j < 5 {
		sat = 1
		val = 1 - 0.2*float64(j)
	} else {
		sat = 0.5
		val = 1 - 0.2*float64(j-5)
	}
	return hsv(hue, sat, val)
}

func hsv(h, s, v float64) Color {
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return Color{
		uint8(clamp01(r+m) * 255),
		uint8(clamp01(g+m) * 255),
		uint8(clamp01(b+m) * 255),
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// TrueColor zamienia wartość kodu 420 (0x00RRGGBB) na kolor.
func TrueColor(v uint32) Color {
	return Color{uint8(v >> 16), uint8(v >> 8), uint8(v)}
}
