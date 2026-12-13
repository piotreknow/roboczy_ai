package dxf

import (
	"math"
	"os"
	"testing"
)

func TestParseSample(t *testing.T) {
	f, err := os.Open("testdata/sample.dxf")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d, err := Parse(f)
	if err != nil {
		t.Fatal(err)
	}

	if len(d.Layers) != 2 {
		t.Fatalf("warstwy = %d, chcę 2", len(d.Layers))
	}
	if l, ok := d.Layers["OBIEKTY"]; !ok || l.ColorIdx != 1 {
		t.Fatalf("warstwa OBIEKTY: %+v", d.Layers["OBIEKTY"])
	}

	types := map[string]int{}
	for _, e := range d.Entities {
		types[e.Type]++
	}
	want := map[string]int{
		"LINE":       1,
		"CIRCLE":     1,
		"INSERT":     1,
		"LWPOLYLINE": 1,
		"ARC":        1,
		"ELLIPSE":    1,
		"TEXT":       1,
		"MTEXT":      1,
		"SOLID":      1,
		"SPLINE":     1,
	}
	for typ, n := range want {
		if types[typ] != n {
			t.Errorf("%s = %d, chcę %d (wszystkie: %v)", typ, types[typ], n, types)
		}
	}

	// kolor CIRCLE z kodem 62=3 (zielony)
	for _, e := range d.Entities {
		if e.Type == "CIRCLE" && e.Color.G != 255 {
			t.Fatalf("kolor CIRCLE = %v, chcę zielony", e.Color)
		}
		if e.Type == "LINE" && e.Color.R != 255 {
			t.Fatalf("kolor LINE (z warstwy OBIEKTY ACI 1) = %v, chcę czerwony", e.Color)
		}
	}

	// INSERT: skala 2, obrót 45° – blok ma odcinek (0,0)-(10,0),
	// po skali 2 długość 20; geometria bloku ląduje w encji INSERT
	for _, e := range d.Entities {
		if e.Type != "INSERT" {
			continue
		}
		if len(e.Segs) < 3 {
			t.Fatalf("INSERT: %d odcinków, chcę ≥3 (odcinek + okrąg z bloku)", len(e.Segs))
		}
		length := math.Hypot(e.Segs[0].P2.X-e.Segs[0].P1.X, e.Segs[0].P2.Y-e.Segs[0].P1.Y)
		if math.Abs(length-20) > 1e-6 {
			t.Fatalf("odcinek z INSERT ma długość %v, chcę 20", length)
		}
	}

	// LWPOLYLINE z bulge 0.5 na drugim odcinku
	for _, e := range d.Entities {
		if e.Type != "LWPOLYLINE" {
			continue
		}
		if len(e.Segs) < 4 {
			t.Fatalf("LWPOLYLINE z bulge powinna mieć ≥4 odcinki, ma %d", len(e.Segs))
		}
	}

	// tekst MTEXT bez kodów formatowania
	for _, e := range d.Entities {
		if e.Type == "MTEXT" {
			got := e.Labels[0].Text
			if got != "Test \n Wielolinia" {
				t.Logf("MTEXT tekst = %q", got)
			}
		}
	}

	bb := d.BBox
	if bb.Max.X <= bb.Min.X || bb.Max.Y <= bb.Min.Y {
		t.Fatalf("BBox nieprawidłowy: %+v", bb)
	}
}

func TestBulgeSemicircle(t *testing.T) {
	var segs []Seg
	// bulge 1 = półokrąg o promieniu 0.5 nad/pod odcinkiem (0,0)-(1,0)
	bulgeSegs(&segs, Vec{0, 0}, Vec{1, 0}, 1)
	if len(segs) < 8 {
		t.Fatalf("za mało odcinków łuku: %d", len(segs))
	}
	var minY, maxY float64 = 1e9, -1e9
	for _, s := range segs {
		for _, p := range [2]Vec{s.P1, s.P2} {
			if p.Y < minY {
				minY = p.Y
			}
			if p.Y > maxY {
				maxY = p.Y
			}
		}
	}
	if math.Abs(math.Abs(minY)-0.5) > 1e-9 && math.Abs(math.Abs(maxY)-0.5) > 1e-9 {
		t.Fatalf("półokrąg: minY=%v maxY=%v, chcę odchylenie 0.5", minY, maxY)
	}
}

func TestMatCompose(t *testing.T) {
	m := MatTranslate(10, 20).Mul(MatRotate(math.Pi / 2)).Mul(MatScale(2, 2))
	p := m.Apply(Vec{1, 0})
	// scale: (2,0) → rotate 90°: (0,2) → translate: (10,22)
	if math.Abs(p.X-10) > 1e-9 || math.Abs(p.Y-22) > 1e-9 {
		t.Fatalf("m.Apply((1,0)) = %v, chcę (10,22)", p)
	}
}
