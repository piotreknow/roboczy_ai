// Package dxf implementuje prosty, szybki parser plików ASCII DXF
// (wersje R12–R2018) i spłaszcza geometrię do odcinków, trójkątów i etykiet.
package dxf

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

type Vec struct{ X, Y float64 }

type Seg struct{ P1, P2 Vec }

type Tri struct{ P1, P2, P3 Vec }

type Label struct {
	Pos    Vec
	Text   string
	Height float64
	RotDeg float64
}

type Color struct{ R, G, B uint8 }

type BBox struct{ Min, Max Vec }

type Layer struct {
	Name     string
	ColorIdx int
	TrueCol  uint32
	HasTrue  bool
	Off      bool
}

type Entity struct {
	Type   string
	Layer  string
	Color  Color
	Segs   []Seg
	Tris   []Tri
	Labels []Label
	bbox   BBox
}

func (e *Entity) BBox() BBox { return e.bbox }

type Doc struct {
	Layers   map[string]Layer
	Blocks   map[string]*Block
	Entities []Entity
	BBox     BBox
}

type Block struct {
	Name    string
	Base    Vec
	rawEnts []*rawEntity
}

type pair struct {
	code int
	str  string
}

func (p pair) key() string { return strings.TrimSpace(p.str) }

func (p pair) num() float64 {
	v, _ := strconv.ParseFloat(strings.TrimSpace(p.str), 64)
	return v
}

type rawEntity struct {
	typ  string
	ps   []pair
}

func (e *rawEntity) f(code int, def float64) float64 {
	for _, p := range e.ps {
		if p.code == code {
			return p.num()
		}
	}
	return def
}

func (e *rawEntity) s(code int, def string) string {
	for _, p := range e.ps {
		if p.code == code {
			return p.key()
		}
	}
	return def
}

func (e *rawEntity) nums(code int) []float64 {
	var out []float64
	for _, p := range e.ps {
		if p.code == code {
			out = append(out, p.num())
		}
	}
	return out
}

const maxDepth = 16

func ParseFile(path string) (*Doc, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f)
}

func Parse(r io.Reader) (*Doc, error) {
	ps, err := readPairs(r)
	if err != nil {
		return nil, err
	}
	if len(ps) < 2 {
		return nil, fmt.Errorf("plik nie wygląda na DXF")
	}
	d := &Doc{Layers: map[string]Layer{}, Blocks: map[string]*Block{}}
	for i := 0; i < len(ps); {
		if ps[i].code != 0 {
			i++
			continue
		}
		if !strings.EqualFold(ps[i].key(), "SECTION") {
			i++
			continue
		}
		name := ""
		if i+1 < len(ps) && ps[i+1].code == 2 {
			name = strings.ToUpper(ps[i+1].key())
		}
		j := i + 2
		for j < len(ps) && !(ps[j].code == 0 && strings.EqualFold(ps[j].key(), "ENDSEC")) {
			j++
		}
		sec := ps[i+2 : j]
		switch name {
		case "TABLES":
			d.parseTables(sec)
		case "BLOCKS":
			d.parseBlocks(sec)
		case "ENTITIES":
			d.parseSection(sec, MatIdent, 0)
		}
		i = j + 1
	}
	d.computeBBox()
	return d, nil
}

func readPairs(r io.Reader) ([]pair, error) {
	br := bufio.NewReaderSize(r, 1<<20)
	var first []byte
	first, err := br.Peek(20)
	if err == nil && strings.HasPrefix(string(first), "AutoCAD Binary DXF") {
		return nil, fmt.Errorf("plik jest w formacie binarnym DXF (zapisz jako ASCII DXF)")
	}
	sc := bufio.NewScanner(br)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	var ps []pair
	dec := charmap.Windows1250.NewDecoder()
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		code, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		if !sc.Scan() {
			break
		}
		val := strings.TrimRight(sc.Text(), "\r\n")
		if code == 0 || code == 2 || code == 8 || code == 7 {
			if !utf8.ValidString(val) {
				if s, err := dec.Bytes([]byte(val)); err == nil {
					val = string(s)
				}
			}
		} else if (code == 1 || code == 3) && !utf8.ValidString(val) {
			if s, err := dec.Bytes([]byte(val)); err == nil {
				val = string(s)
			}
		}
		ps = append(ps, pair{code, val})
	}
	return ps, sc.Err()
}

func (d *Doc) parseTables(sec []pair) {
	for i := 0; i < len(sec); i++ {
		if sec[i].code != 0 || !strings.EqualFold(sec[i].key(), "LAYER") {
			continue
		}
		var l Layer
		for j := i + 1; j < len(sec) && sec[j].code != 0; j++ {
			switch sec[j].code {
			case 2:
				l.Name = sec[j].key()
			case 62:
				v := int(sec[j].num())
				l.ColorIdx = v
				if v < 0 {
					l.Off = true
				}
			case 420:
				l.TrueCol = uint32(sec[j].num())
				l.HasTrue = true
			}
		}
		if l.Name != "" {
			d.Layers[strings.ToUpper(l.Name)] = l
		}
	}
}

func (d *Doc) parseBlocks(sec []pair) {
	for i := 0; i < len(sec); i++ {
		if sec[i].code != 0 || !strings.EqualFold(sec[i].key(), "BLOCK") {
			continue
		}
		b := &Block{}
		j := i + 1
		for ; j < len(sec) && sec[j].code != 0; j++ {
			switch sec[j].code {
			case 2:
				b.Name = sec[j].key()
			case 10:
				b.Base.X = sec[j].num()
			case 20:
				b.Base.Y = sec[j].num()
			}
		}
		ents, _ := splitEntities(sec[j:], "ENDBLK")
		b.rawEnts = ents
		if b.Name != "" {
			d.Blocks[strings.ToUpper(b.Name)] = b
		}
		i = j
	}
}

// splitEntities dzieli listę par na surowe encje aż do (bez) terminatora.
func splitEntities(sec []pair, stop string) ([]*rawEntity, string) {
	var out []*rawEntity
	var last string
	for i := 0; i < len(sec); i++ {
		if sec[i].code != 0 {
			continue
		}
		key := strings.ToUpper(sec[i].key())
		if key == "ENDSEC" {
			break
		}
		if key == stop {
			return out, key
		}
		if key == "VERTEX" || key == "SEQEND" {
			continue
		}
		j := i + 1
		for ; j < len(sec) && sec[j].code != 0; j++ {
		}
		out = append(out, &rawEntity{typ: key, ps: sec[i+1 : j]})
		i = j - 1
	}
	return out, last
}

func (d *Doc) parseSection(sec []pair, m Mat, depth int) {
	if depth > maxDepth {
		return
	}
	i := 0
	for i < len(sec) {
		if sec[i].code != 0 {
			i++
			continue
		}
		key := strings.ToUpper(sec[i].key())
		j := i + 1
		for ; j < len(sec) && sec[j].code != 0; j++ {
		}
		raw := &rawEntity{typ: key, ps: sec[i+1 : j]}
		switch key {
		case "POLYLINE":
			var verts []*rawEntity
			k := j
			for k < len(sec) {
				if sec[k].code != 0 {
					k++
					continue
				}
				vk := strings.ToUpper(sec[k].key())
				if vk == "SEQEND" {
					l := k + 1
					for ; l < len(sec) && sec[l].code != 0; l++ {
					}
					k = l
					break
				}
				if vk != "VERTEX" {
					break
				}
				l := k + 1
				for ; l < len(sec) && sec[l].code != 0; l++ {
				}
				verts = append(verts, &rawEntity{typ: "VERTEX", ps: sec[k+1 : l]})
				k = l
			}
			d.buildPolyline(raw, verts, m, depth)
			i = k
			continue
		case "ENDSEC", "ENDBLK", "BLOCK":
			i = j
			continue
		default:
			d.buildEntity(raw, m, depth, ColorACI(7))
		}
		i = j
	}
}

func (d *Doc) layerColor(name string, def Color) (Color, bool) {
	if l, ok := d.Layers[strings.ToUpper(name)]; ok {
		if l.HasTrue {
			return TrueColor(l.TrueCol), true
		}
		if l.ColorIdx > 0 {
			return ColorACI(l.ColorIdx), true
		}
		if l.ColorIdx < 0 {
			return ColorACI(-l.ColorIdx), true
		}
	}
	return def, false
}

func (d *Doc) resolveColor(e *rawEntity, layer string, inherited Color) Color {
	var has420 bool
	var t uint32
	for _, p := range e.ps {
		if p.code == 420 {
			t = uint32(p.num())
			has420 = true
			break
		}
	}
	if has420 {
		return TrueColor(t)
	}
	for _, p := range e.ps {
		if p.code == 62 {
			v := int(p.num())
			if v == 0 {
				return inherited
			}
			return ColorACI(abs(v))
		}
	}
	if c, ok := d.layerColor(layer, inherited); ok {
		return c
	}
	return inherited
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (d *Doc) buildEntity(e *rawEntity, m Mat, depth int, inherited Color) {
	layer := e.s(8, "0")
	col := d.resolveColor(e, layer, inherited)
	ent := &Entity{Type: e.typ, Layer: layer, Color: col}

	switch e.typ {
	case "INSERT":
		d.expandInsert(e, m, depth, col, ent)
		if len(ent.Segs)+len(ent.Tris)+len(ent.Labels) == 0 {
			return
		}
	case "LINE":
		p1 := m.Apply(Vec{e.f(10, 0), e.f(20, 0)})
		p2 := m.Apply(Vec{e.f(11, 0), e.f(21, 0)})
		ent.Segs = append(ent.Segs, Seg{p1, p2})
	case "POINT":
		p := m.Apply(Vec{e.f(10, 0), e.f(20, 0)})
		ent.Segs = append(ent.Segs, Seg{p, p})
	case "CIRCLE":
		c := m.Apply(Vec{e.f(10, 0), e.f(20, 0)})
		r := e.f(40, 0) * m.Scale()
		flattenArc(&ent.Segs, c, r, 0, 2*math.Pi)
	case "ARC":
		c := m.Apply(Vec{e.f(10, 0), e.f(20, 0)})
		r := e.f(40, 0) * m.Scale()
		a0 := rad(e.f(50, 0))
		a1 := rad(e.f(51, 0))
		sweep := a1 - a0
		for sweep <= 0 {
			sweep += 2 * math.Pi
		}
		if math.Abs(sweep-2*math.Pi) < 1e-9 {
			flattenArc(&ent.Segs, c, r, a0, 2*math.Pi)
		} else {
			flattenArc(&ent.Segs, c, r, a0, sweep)
		}
	case "ELLIPSE":
		d.buildEllipse(e, m, ent)
	case "LWPOLYLINE":
		d.buildLwPolyline(e, m, ent, false)
	case "POLYLINE":
		// obsługiwane w parseSection
	case "SPLINE":
		d.buildSpline(e, m, ent)
	case "LEADER":
		d.buildLwPolyline(e, m, ent, true)
	case "SOLID", "TRACE":
		d.buildQuad(e, m, ent, true)
	case "3DFACE":
		d.buildQuad(e, m, ent, false)
	case "TEXT", "MTEXT", "ATTRIB", "ATTDEF":
		if e.typ == "ATTRIB" || e.typ == "ATTDEF" {
			return
		}
		d.buildText(e, m, ent)
	default:
		return
	}
	ent.computeBBox()
	if len(ent.Segs)+len(ent.Tris)+len(ent.Labels) > 0 {
		d.Entities = append(d.Entities, *ent)
	}
}

func (d *Doc) expandInsert(e *rawEntity, m Mat, depth int, col Color, ent *Entity) {
	name := strings.ToUpper(e.s(2, ""))
	blk, ok := d.Blocks[name]
	if !ok || depth >= maxDepth {
		return
	}
	ip := Vec{e.f(10, 0), e.f(20, 0)}
	sx := e.f(41, 1)
	sy := e.f(42, 1)
	if sx == 0 {
		sx = 1
	}
	if sy == 0 {
		sy = 1
	}
	rot := rad(e.f(50, 0))
	mi := MatTranslate(ip.X, ip.Y).
		Mul(MatRotate(rot)).
		Mul(MatScale(sx, sy)).
		Mul(m)

	ncol := e.f(70, 0)
	nrow := e.f(71, 0)
	csx := e.f(44, 0)
	rsy := e.f(45, 0)
	if ncol < 1 {
		ncol = 1
	}
	if nrow < 1 {
		nrow = 1
	}
	if ncol*nrow > 1000 {
		ncol, nrow = 1, 1
	}
	for r := 0; r < int(nrow); r++ {
		for c := 0; c < int(ncol); c++ {
			mt := MatTranslate(-blk.Base.X+csx*float64(c), -blk.Base.Y+rsy*float64(r)).Mul(mi)
			d.buildBlockEnts(blk.rawEnts, mt, depth+1, col, ent)
		}
	}
}

func (d *Doc) buildBlockEnts(ents []*rawEntity, m Mat, depth int, col Color, ent *Entity) {
	if depth > maxDepth {
		return
	}
	for _, re := range ents {
		switch re.typ {
		case "INSERT":
			d.expandInsert(re, m, depth, col, ent)
		case "LINE":
			p1 := m.Apply(Vec{re.f(10, 0), re.f(20, 0)})
			p2 := m.Apply(Vec{re.f(11, 0), re.f(21, 0)})
			ent.Segs = append(ent.Segs, Seg{p1, p2})
		case "POINT":
			p := m.Apply(Vec{re.f(10, 0), re.f(20, 0)})
			ent.Segs = append(ent.Segs, Seg{p, p})
		case "CIRCLE":
			c := m.Apply(Vec{re.f(10, 0), re.f(20, 0)})
			flattenArc(&ent.Segs, c, re.f(40, 0)*m.Scale(), 0, 2*math.Pi)
		case "ARC":
			c := m.Apply(Vec{re.f(10, 0), re.f(20, 0)})
			a0 := rad(re.f(50, 0))
			a1 := rad(re.f(51, 0))
			sweep := a1 - a0
			for sweep <= 0 {
				sweep += 2 * math.Pi
			}
			flattenArc(&ent.Segs, c, re.f(40, 0)*m.Scale(), a0, sweep)
		case "ELLIPSE":
			sub := &Entity{}
			d.buildEllipse(re, m, sub)
			ent.Segs = append(ent.Segs, sub.Segs...)
		case "LWPOLYLINE", "LEADER":
			d.buildLwPolyline(re, m, ent, re.typ == "LEADER")
		case "SPLINE":
			sub := &Entity{}
			d.buildSpline(re, m, sub)
			ent.Segs = append(ent.Segs, sub.Segs...)
		case "SOLID", "TRACE":
			sub := &Entity{}
			d.buildQuad(re, m, sub, true)
			ent.Tris = append(ent.Tris, sub.Tris...)
		case "3DFACE":
			sub := &Entity{}
			d.buildQuad(re, m, sub, false)
			ent.Tris = append(ent.Tris, sub.Tris...)
		case "TEXT", "MTEXT":
			sub := &Entity{}
			d.buildText(re, m, sub)
			ent.Labels = append(ent.Labels, sub.Labels...)
		case "POLYLINE":
			var verts []*rawEntity
			// wewnątrz bloku encje są już rozdzielone, POLYLINE trafia tu
			// bez VERTEX tylko wtedy, gdy brak geometrii – pomijamy
			_ = verts
		}
	}
}

func (d *Doc) buildPolyline(e *rawEntity, verts []*rawEntity, m Mat, depth int) {
	layer := e.s(8, "0")
	col := d.resolveColor(e, layer, ColorACI(7))
	ent := &Entity{Type: "POLYLINE", Layer: layer, Color: col}
	var pts []Vec
	var bulges []float64
	closed := int(e.f(70, 0))&1 == 1
	for _, v := range verts {
		if vf := int(v.f(70, 0)); vf&128 != 0 && vf&64 != 0 {
			continue
		}
		pts = append(pts, Vec{v.f(10, 0), v.f(20, 0)})
		bulges = append(bulges, v.f(42, 0))
	}
	addPath(&ent.Segs, pts, bulges, closed, m)
	ent.computeBBox()
	if len(ent.Segs) > 0 {
		d.Entities = append(d.Entities, *ent)
	}
}

func (d *Doc) buildLwPolyline(e *rawEntity, m Mat, ent *Entity, _ bool) {
	var pts []Vec
	var bulges []float64
	var pendingX float64
	hasX := false
	closed := false
	for _, p := range e.ps {
		switch p.code {
		case 70:
			closed = int(p.num())&1 == 1
		case 10:
			pendingX = p.num()
			hasX = true
		case 20:
			if hasX {
				pts = append(pts, Vec{pendingX, p.num()})
				bulges = append(bulges, 0)
				hasX = false
			}
		case 42:
			if len(bulges) > 0 {
				bulges[len(bulges)-1] = p.num()
			}
		}
	}
	addPath(&ent.Segs, pts, bulges, closed, m)
}

func addPath(out *[]Seg, pts []Vec, bulges []float64, closed bool, m Mat) {
	n := len(pts)
	if n == 0 {
		return
	}
	emit := func(p1, p2 Vec, b float64) {
		w1 := m.Apply(p1)
		w2 := m.Apply(p2)
		if b != 0 {
			bulgeSegs(out, w1, w2, b)
		} else {
			*out = append(*out, Seg{w1, w2})
		}
	}
	for i := 0; i < n-1; i++ {
		b := 0.0
		if i < len(bulges) {
			b = bulges[i]
		}
		emit(pts[i], pts[i+1], b)
	}
	if closed && n > 1 {
		b := 0.0
		if len(bulges) >= n {
			b = bulges[n-1]
		}
		emit(pts[n-1], pts[0], b)
	} else if closed && n > 0 {
		// zamknięty punkt o jednym wierzchołku – nic
	}
}

func (d *Doc) buildEllipse(e *rawEntity, m Mat, ent *Entity) {
	c := Vec{e.f(10, 0), e.f(20, 0)}
	maj := Vec{e.f(11, 0), e.f(21, 0)}
	ratio := e.f(40, 1)
	if ratio <= 0 {
		ratio = 1
	}
	t0 := e.f(41, 0)
	t1 := e.f(42, 2*math.Pi)
	if t1 <= t0 {
		t1 += 2 * math.Pi
	}
	ma := math.Hypot(maj.X, maj.Y)
	if ma == 0 {
		return
	}
	mi := ma * ratio
	ux, uy := maj.X/ma, maj.Y/ma
	ca := math.Atan2(uy, ux)
	scale := m.Scale()
	ma *= scale
	mi *= scale
	cw := m.Apply(c)
	n := segsFor(math.Max(ma, mi), t1-t0)
	prev := ellipticalPoint(cw, ca, ma, mi, t0)
	for k := 1; k <= n; k++ {
		t := t0 + (t1-t0)*float64(k)/float64(n)
		p := ellipticalPoint(cw, ca, ma, mi, t)
		ent.Segs = append(ent.Segs, Seg{prev, p})
		prev = p
	}
}

func ellipticalPoint(c Vec, axisAngle, a, b, t float64) Vec {
	ca, sa := math.Cos(axisAngle), math.Sin(axisAngle)
	x := a * math.Cos(t)
	y := b * math.Sin(t)
	return Vec{c.X + ca*x - sa*y, c.Y + sa*x + ca*y}
}

func (d *Doc) buildSpline(e *rawEntity, m Mat, ent *Entity) {
	var ctrl []Vec
	var knots []float64
	degree := int(e.f(71, 3))
	if degree < 1 {
		degree = 3
	}
	for _, p := range e.ps {
		switch p.code {
		case 10:
			ctrl = append(ctrl, Vec{p.num(), 0})
		case 20:
			if len(ctrl) > 0 {
				ctrl[len(ctrl)-1].Y = p.num()
			}
		case 40:
			knots = append(knots, p.num())
		}
	}
	if len(ctrl) < 2 {
		return
	}
	var pts []Vec
	if len(knots) >= len(ctrl)+degree+1 {
		n := 12 * len(ctrl)
		if n > 4000 {
			n = 4000
		}
		if n < 32 {
			n = 32
		}
		ta := knots[degree]
		tb := knots[len(ctrl)]
		for k := 0; k <= n; k++ {
			t := ta + (tb-ta)*float64(k)/float64(n)
			pts = append(pts, deBoor(ctrl, knots, degree, t))
		}
	} else {
		pts = ctrl
	}
	for i := 0; i+1 < len(pts); i++ {
		ent.Segs = append(ent.Segs, Seg{m.Apply(pts[i]), m.Apply(pts[i+1])})
	}
}

func deBoor(ctrl []Vec, knots []float64, degree int, t float64) Vec {
	n := len(ctrl)
	k := degree
	for k < n-1 && t >= knots[k+1] {
		k++
	}
	k = minInt(k+degree, n-1)
	d := make([]Vec, degree+1)
	for j := 0; j <= degree; j++ {
		idx := k - degree + j
		if idx < 0 {
			idx = 0
		}
		if idx > n-1 {
			idx = n - 1
		}
		d[j] = ctrl[idx]
	}
	for r := 1; r <= degree; r++ {
		for j := degree; j >= r; j-- {
			i := k - degree + j
			if i < 0 {
				i = 0
			}
			denom := knots[minInt(i+degree-r+1, len(knots)-1)] - knots[minInt(i, len(knots)-1)]
			a := 0.0
			if denom != 0 {
				a = (t - knots[minInt(i, len(knots)-1)]) / denom
			}
			d[j] = Vec{d[j-1].X + a*(d[j].X-d[j-1].X), d[j-1].Y + a*(d[j].Y-d[j-1].Y)}
		}
	}
	return d[degree]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (d *Doc) buildQuad(e *rawEntity, m Mat, ent *Entity, solidOrder bool) {
	p := make([]Vec, 4)
	for i := 0; i < 4; i++ {
		p[i] = m.Apply(Vec{e.f(10+i, 0), e.f(20+i, 0)})
	}
	p3x := e.f(13, math.MaxFloat64)
	p3y := e.f(23, math.MaxFloat64)
	if p3x == math.MaxFloat64 || p3y == math.MaxFloat64 {
		p[3] = p[2]
	}
	if p[3] == p[2] {
		p[3] = p[2]
	}
	if solidOrder {
		ent.Tris = append(ent.Tris, Tri{p[0], p[1], p[3]}, Tri{p[0], p[3], p[2]})
	} else {
		ent.Tris = append(ent.Tris, Tri{p[0], p[1], p[2]}, Tri{p[0], p[2], p[3]})
	}
}

func (d *Doc) buildText(e *rawEntity, m Mat, ent *Entity) {
	txt := e.s(1, "")
	if extra := e.s(3, ""); extra != "" && e.typ == "MTEXT" {
		var chunks []string
		for _, p := range e.ps {
			if p.code == 3 {
				chunks = append(chunks, p.str)
			}
		}
		txt = strings.Join(chunks, "") + txt
	}
	txt = cleanMText(txt)
	if strings.TrimSpace(txt) == "" {
		return
	}
	h := e.f(40, 2.5)
	if h <= 0 {
		h = 2.5
	}
	halign := int(e.f(72, 0))
	valign := int(e.f(73, 0))
	x := e.f(10, 0)
	y := e.f(20, 0)
	if e.typ == "MTEXT" {
		if e.f(71, 0) != 0 {
			// wyrównanie MTEXT – pomijamy, punkty wstawienia wystarczą
		}
	} else if halign != 0 || valign != 0 {
		ax, ay := e.f(11, 0), e.f(21, 0)
		if ax != 0 || ay != 0 {
			x, y = ax, ay
		}
	}
	pos := m.Apply(Vec{x, y})
	rot := e.f(50, 0)
	ent.Labels = append(ent.Labels, Label{Pos: pos, Text: txt, Height: h * m.Scale(), RotDeg: rot})
}

func cleanMText(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '{' || c == '}':
			continue
		case c == '\\':
			if i+1 < len(s) {
				n := s[i+1]
				switch n {
				case 'P':
					b.WriteByte('\n')
					i++
				case '~':
					b.WriteByte(' ')
					i++
				case 'A', 'C', 'F', 'H', 'Q', 'T', 'W', 'p', 'c', 'f', 'h', 'q', 't', 'w':
					j := i + 1
					depth := 0
					for ; j < len(s); j++ {
						if s[j] == ';' && depth == 0 {
							break
						}
						if s[j] == '[' {
							depth++
						}
					}
					if j < len(s) {
						i = j
					} else {
						i = len(s)
					}
				case '\\':
					b.WriteByte('\\')
					i++
				default:
					i++
				}
			}
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

func (e *Entity) computeBBox() {
	first := true
	upd := func(p Vec) {
		if first {
			e.bbox.Min = p
			e.bbox.Max = p
			first = false
			return
		}
		if p.X < e.bbox.Min.X {
			e.bbox.Min.X = p.X
		}
		if p.Y < e.bbox.Min.Y {
			e.bbox.Min.Y = p.Y
		}
		if p.X > e.bbox.Max.X {
			e.bbox.Max.X = p.X
		}
		if p.Y > e.bbox.Max.Y {
			e.bbox.Max.Y = p.Y
		}
	}
	for _, s := range e.Segs {
		upd(s.P1)
		upd(s.P2)
	}
	for _, t := range e.Tris {
		upd(t.P1)
		upd(t.P2)
		upd(t.P3)
	}
	for _, l := range e.Labels {
		upd(l.Pos)
	}
	if first {
		e.bbox = BBox{}
	}
}

func (d *Doc) computeBBox() {
	first := true
	for i := range d.Entities {
		e := &d.Entities[i]
		if len(e.Segs)+len(e.Tris)+len(e.Labels) == 0 {
			continue
		}
		bb := e.bbox
		if first {
			d.BBox = bb
			first = false
			continue
		}
		if bb.Min.X < d.BBox.Min.X {
			d.BBox.Min.X = bb.Min.X
		}
		if bb.Min.Y < d.BBox.Min.Y {
			d.BBox.Min.Y = bb.Min.Y
		}
		if bb.Max.X > d.BBox.Max.X {
			d.BBox.Max.X = bb.Max.X
		}
		if bb.Max.Y > d.BBox.Max.Y {
			d.BBox.Max.Y = bb.Max.Y
		}
	}
}

func rad(deg float64) float64 { return deg * math.Pi / 180 }

func segsFor(r, sweep float64) int {
	if r <= 0 {
		return 1
	}
	n := int(math.Abs(sweep) / 0.03)
	if n < 8 {
		n = 8
	}
	if n > 2048 {
		n = 2048
	}
	return n
}

func flattenArc(out *[]Seg, c Vec, r float64, a0, sweep float64) {
	n := segsFor(r, sweep)
	px := c.X + r*math.Cos(a0)
	py := c.Y + r*math.Sin(a0)
	for k := 1; k <= n; k++ {
		a := a0 + sweep*float64(k)/float64(n)
		x := c.X + r*math.Cos(a)
		y := c.Y + r*math.Sin(a)
		*out = append(*out, Seg{Vec{px, py}, Vec{x, y}})
		px, py = x, y
	}
}

func bulgeSegs(out *[]Seg, p1, p2 Vec, b float64) {
	chord := math.Hypot(p2.X-p1.X, p2.Y-p1.Y)
	if chord == 0 {
		return
	}
	theta := 4 * math.Atan(b)
	r := chord / (2 * math.Abs(math.Sin(theta/2)))
	if math.IsNaN(r) || math.IsInf(r, 0) {
		*out = append(*out, Seg{p1, p2})
		return
	}
	ap := math.Sqrt(math.Max(0, r*r-chord*chord/4))
	ux, uy := (p2.X-p1.X)/chord, (p2.Y-p1.Y)/chord
	nx, ny := -uy, ux
	c := Vec{p1.X + (p2.X-p1.X)/2, p1.Y + (p2.Y-p1.Y)/2}
	if b > 0 {
		c.X += nx * ap
		c.Y += ny * ap
	} else {
		c.X -= nx * ap
		c.Y -= ny * ap
	}
	a0 := math.Atan2(p1.Y-c.Y, p1.X-c.X)
	flattenArc(out, c, r, a0, theta)
}
