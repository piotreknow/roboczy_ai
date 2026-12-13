// Package ui zawiera okno podglądu plików DXF oparte o Ebiten.
package ui

import (
	"bytes"
	"fmt"
	"image/color"
	"math"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"

	"dxfviewer/ctxmenu"
	"dxfviewer/dxf"
	"dxfviewer/filedlg"
)

const (
	tabBarH   = 30
	statusH   = 26
	lineWidth = 1.5
)

var (
	bgColor     = color.RGBA{0x14, 0x16, 0x1a, 0xff}
	tabBg       = color.RGBA{0x1e, 0x21, 0x27, 0xff}
	tabActiveBg = color.RGBA{0x33, 0x38, 0x42, 0xff}
	textCol     = color.RGBA{0xd8, 0xdc, 0xe2, 0xff}
	textDim     = color.RGBA{0x8a, 0x91, 0x9c, 0xff}
	statusBg    = color.RGBA{0x1e, 0x21, 0x27, 0xff}
)

type Loaded struct {
	Path   string
	Doc    *dxf.Doc
	Err    error
	Fitted bool
	CamX   float64
	CamY   float64
	Zoom   float64
}

type Viewer struct {
	docs      []*Loaded
	active    int
	w, h      int
	face      *text.GoTextFace
	whiteImg  *ebiten.Image
	dragging  bool
	dragBtn   ebiten.MouseButton
	lastX     float64
	lastY     float64
	tabRects  [][2]float64
	hoverText string

	btnRect       [2]float64
	btnRectOK     bool
	menuInstalled bool
	toast         string
	toastFrames   int

	fileBtnRect  [2]float64
	fileBtnOK    bool
	dropCh       <-chan []string
	loadingFiles bool
}

func New(paths []string) *Viewer {
	v := &Viewer{whiteImg: nil}
	v.menuInstalled, _ = ctxmenu.Installed()
	for _, p := range paths {
		l := &Loaded{Path: p, Zoom: 1}
		l.Doc, l.Err = dxf.ParseFile(p)
		v.docs = append(v.docs, l)
	}
	if len(v.docs) == 0 {
		l := &Loaded{Zoom: 1}
		v.docs = append(v.docs, l)
		v.active = 0
	}
	return v
}

func (v *Viewer) activeDoc() *Loaded { return v.docs[v.active] }

// SetDropChannel ustawia kanał, z którego pobierane są ścieżki plików
// przeciągnięte na okno (zob. pakiet windrop).
func (v *Viewer) SetDropChannel(ch <-chan []string) { v.dropCh = ch }

func (v *Viewer) openFiles(paths []string) {
	first := len(v.docs)
	for _, p := range paths {
		if strings.EqualFold(filepath.Ext(p), ".dxf") {
			l := &Loaded{Path: p, Zoom: 1}
			l.Doc, l.Err = dxf.ParseFile(p)
			v.docs = append(v.docs, l)
		}
	}
	if len(v.docs) == first {
		v.toast = "Nie wybrano plików .dxf"
		v.toastFrames = 240
		return
	}
	v.active = first
	v.activeDoc().ensureFitted(v)
}

func (v *Viewer) pickFiles() {
	paths, err := filedlg.OpenDXF()
	if err != nil {
		v.toast = "Nie udało się otworzyć okna wyboru plików: " + err.Error()
		v.toastFrames = 300
		return
	}
	if len(paths) == 0 {
		return
	}
	v.openFiles(paths)
}

func (v *Viewer) fit(l *Loaded) {
	if l.Doc == nil {
		l.Zoom = 1
		l.CamX, l.CamY = 0, 0
		l.Fitted = true
		return
	}
	v.w, v.h = ebiten.WindowSize()
	vw := float64(v.w - 40)
	vh := float64(v.h - tabBarH - statusH - 40)
	if vw <= 0 || vh <= 0 {
		vw, vh = 800, 600
	}
	bb := l.Doc.BBox
	dx := bb.Max.X - bb.Min.X
	dy := bb.Max.Y - bb.Min.Y
	if dx <= 0 && dy <= 0 {
		l.Zoom = 1
		l.CamX, l.CamY = 0, 0
		l.Fitted = true
		return
	}
	zx := vw / dx
	zy := vh / dy
	z := math.Min(zx, zy)
	if math.IsInf(z, 0) || math.IsNaN(z) {
		z = 1
	}
	if z > 1e6 {
		z = 1e6
	}
	if z < 1e-9 {
		z = 1e-9
	}
	l.Zoom = z
	l.CamX = (bb.Min.X + bb.Max.X) / 2
	l.CamY = (bb.Min.Y + bb.Max.Y) / 2
	l.Fitted = true
}

func (l *Loaded) ensureFitted(v *Viewer) {
	if !l.Fitted && l.Doc != nil {
		v.fit(l)
	}
}

func (v *Viewer) toScreen(l *Loaded, wx, wy float64) (float64, float64) {
	sx := (wx-l.CamX)*l.Zoom + float64(v.w)/2
	sy := float64(v.h)/2 - (wy-l.CamY)*l.Zoom
	return sx, sy
}

func (v *Viewer) toWorld(l *Loaded, sx, sy float64) (float64, float64) {
	wx := (sx-float64(v.w)/2)/l.Zoom + l.CamX
	wy := l.CamY - (sy-float64(v.h)/2)/l.Zoom
	return wx, wy
}

func (v *Viewer) Update() error {
	v.w, v.h = ebiten.WindowSize()
	mx, my := ebiten.CursorPositionF()

	l := v.activeDoc()
	l.ensureFitted(v)

	select {
	case paths := <-v.dropCh:
		if len(paths) > 0 {
			v.openFiles(paths)
		}
	default:
	}

	_, wy := ebiten.Wheel()
	if wy != 0 && my >= tabBarH && my < float64(v.h-statusH) {
		f := math.Pow(1.15, wy)
		wx0, wy0 := v.toWorld(l, mx, my)
		l.Zoom = clampZoom(l.Zoom * f)
		wx1, wy1 := v.toWorld(l, mx, my)
		l.CamX += wx0 - wx1
		l.CamY += wy0 - wy1
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF) || inpututil.IsKeyJustPressed(ebiten.KeyHome) {
		v.fit(l)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadAdd) {
		l.Zoom = clampZoom(l.Zoom * 1.25)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadSubtract) {
		l.Zoom = clampZoom(l.Zoom / 1.25)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) || inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
		v.active = (v.active + 1) % len(v.docs)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
		v.active = (v.active - 1 + len(v.docs)) % len(v.docs)
	}

	pan := ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle) || ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
	left := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && my < tabBarH {
		if v.fileBtnOK && mx >= v.fileBtnRect[0] && mx < v.fileBtnRect[1] {
			v.pickFiles()
			return nil
		}
		for i, r := range v.tabRects {
			if mx >= r[0] && mx < r[1] {
				v.active = i
				break
			}
		}
	} else if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && v.btnRectOK &&
		my >= float64(v.h-statusH) && mx >= v.btnRect[0] && mx < v.btnRect[1] {
		v.toggleContextMenu()
	} else if left && my >= tabBarH && my < float64(v.h-statusH) {
		pan = true
		v.dragBtn = ebiten.MouseButtonLeft
	}

	if pan {
		if !v.dragging {
			v.dragging = true
			v.lastX, v.lastY = float64(mx), float64(my)
		}
		dx := (float64(mx) - v.lastX) / l.Zoom
		dy := (float64(my) - v.lastY) / l.Zoom
		l.CamX -= dx
		l.CamY += dy
		v.lastX, v.lastY = float64(mx), float64(my)
	} else {
		v.dragging = false
	}
	if v.toastFrames > 0 {
		v.toastFrames--
	}
	return nil
}

func (v *Viewer) toggleContextMenu() {
	var err error
	if v.menuInstalled {
		err = ctxmenu.Uninstall()
	} else {
		err = ctxmenu.Install()
	}
	if err != nil {
		v.toast = "Nie udało się: " + err.Error()
		v.toastFrames = 360
		return
	}
	v.menuInstalled = !v.menuInstalled
	if v.menuInstalled {
		v.toast = "Dodano „Podgląd DXF” do menu kontekstowego plików .dxf"
	} else {
		v.toast = "Usunięto wpis „Podgląd DXF” z menu kontekstowego"
	}
	v.toastFrames = 360
}

func clampZoom(z float64) float64 {
	if z < 1e-9 {
		return 1e-9
	}
	if z > 1e9 {
		return 1e9
	}
	return z
}

func (v *Viewer) visibleColor(c dxf.Color) color.RGBA {
	if int(c.R)+int(c.G)+int(c.B) < 90 {
		return color.RGBA{200, 200, 200, 255}
	}
	return color.RGBA{c.R, c.G, c.B, 255}
}

func (v *Viewer) Draw(screen *ebiten.Image) {
	screen.Fill(bgColor)
	v.drawTabs(screen)
	l := v.activeDoc()
	v.drawDoc(screen, l)
	v.drawStatus(screen, l)
}

func (v *Viewer) drawTabs(screen *ebiten.Image) {
	vector.DrawFilledRect(screen, 0, 0, float32(v.w), tabBarH, tabBg, false)
	f := v.face13()
	filesLabel := "+ Pliki"
	fw, _ := text.Measure(filesLabel, f, tabBarH)
	fw += 24
	vector.DrawFilledRect(screen, 8, 3, float32(fw), tabBarH-6, tabActiveBg, false)
	text.Draw(screen, filesLabel, f, &text.DrawOptions{
		LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignCenter, SecondaryAlign: text.AlignCenter},
		GeoM:          v.tabGeo(8+fw/2, tabBarH/2),
	})
	v.fileBtnRect = [2]float64{8, 8 + fw}
	v.fileBtnOK = true

	v.tabRects = v.tabRects[:0]
	x := 8.0 + fw + 16
	for i, d := range v.docs {
		name := filepath.Base(d.Path)
		if d.Err != nil {
			name = "! " + name
		}
		w, _ := text.Measure(name, v.face13(), tabBarH)
		w += 24
		clr := tabBg
		if i == v.active {
			clr = tabActiveBg
		}
		vector.DrawFilledRect(screen, float32(x), 3, float32(w), tabBarH-6, clr, false)
		text.Draw(screen, name, v.face13(), &text.DrawOptions{
			LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignCenter, SecondaryAlign: text.AlignCenter},
			GeoM:          v.tabGeo(x+w/2, tabBarH/2),
		})
		v.tabRects = append(v.tabRects, [2]float64{x, x + w})
		x += w + 4
	}
}

func (v *Viewer) tabGeo(cx, cy float64) ebiten.GeoM {
	var g ebiten.GeoM
	g.Translate(-cx, -cy)
	g.Translate(cx, cy)
	return g
}

func (v *Viewer) face13() *text.GoTextFace {
	if v.face == nil {
		src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
		if err != nil {
			return nil
		}
		v.face = &text.GoTextFace{Source: src, Size: 13}
	}
	return v.face
}

func (v *Viewer) drawDoc(screen *ebiten.Image, l *Loaded) {
	if l.Doc == nil && l.Err == nil {
		v.drawHelp(screen)
		return
	}
	if l.Err != nil {
		msg := fmt.Sprintf("Nie udało się wczytać pliku: %v", l.Err)
		text.Draw(screen, msg, v.face13(), &text.DrawOptions{
			LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignCenter, SecondaryAlign: text.AlignCenter},
			GeoM:          v.tabGeo(float64(v.w)/2, float64(v.h)/2),
		})
		return
	}
	l.ensureFitted(v)
	bb := l.Doc.BBox
	vx0, vy1 := v.toWorld(l, 0, float64(v.h-statusH))
	vx1, vy0 := v.toWorld(l, float64(v.w), tabBarH)
	_ = bb
	for i := range l.Doc.Entities {
		e := &l.Doc.Entities[i]
		b := e.BBox()
		if b.Max.X < vx0 || b.Min.X > vx1 || b.Max.Y < vy0 || b.Min.Y > vy1 {
			continue
		}
		clr := v.visibleColor(e.Color)
		v.drawSegs(screen, l, e.Segs, clr)
		v.drawTris(screen, l, e.Tris, clr)
		v.drawLabels(screen, l, e.Labels, clr)
	}
}

func (v *Viewer) drawSegs(screen *ebiten.Image, l *Loaded, segs []dxf.Seg, clr color.RGBA) {
	for _, s := range segs {
		x1, y1 := v.toScreen(l, s.P1.X, s.P1.Y)
		x2, y2 := v.toScreen(l, s.P2.X, s.P2.Y)
		if s.P1 == s.P2 {
			vector.DrawFilledCircle(screen, float32(x1), float32(y1), 1.6, clr, true)
			continue
		}
		vector.StrokeLine(screen, float32(x1), float32(y1), float32(x2), float32(y2), lineWidth, clr, true)
	}
}

func (v *Viewer) whiteImage() *ebiten.Image {
	if v.whiteImg == nil {
		v.whiteImg = ebiten.NewImage(1, 1)
		v.whiteImg.Fill(color.White)
	}
	return v.whiteImg
}

func (v *Viewer) drawTris(screen *ebiten.Image, l *Loaded, tris []dxf.Tri, clr color.RGBA) {
	if len(tris) == 0 {
		return
	}
	p := &vector.Path{}
	for _, t := range tris {
		x1, y1 := v.toScreen(l, t.P1.X, t.P1.Y)
		x2, y2 := v.toScreen(l, t.P2.X, t.P2.Y)
		x3, y3 := v.toScreen(l, t.P3.X, t.P3.Y)
		p.MoveTo(float32(x1), float32(y1))
		p.LineTo(float32(x2), float32(y2))
		p.LineTo(float32(x3), float32(y3))
		p.Close()
	}
	vs, is := p.AppendVerticesAndIndicesForFilling(nil, nil)
	for i := range vs {
		vs[i].ColorR = float32(clr.R) / 255
		vs[i].ColorG = float32(clr.G) / 255
		vs[i].ColorB = float32(clr.B) / 255
		vs[i].ColorA = 1
	}
	op := &ebiten.DrawTrianglesOptions{AntiAlias: true}
	op.Address = ebiten.AddressRepeat
	screen.DrawTriangles(vs, is, v.whiteImage(), op)
}

func (v *Viewer) drawLabels(screen *ebiten.Image, l *Loaded, labels []dxf.Label, clr color.RGBA) {
	f := v.face13()
	if f == nil {
		return
	}
	for _, lb := range labels {
		k := lb.Height * l.Zoom / 13
		if k < 0.5 {
			k = 0.5
		}
		if k > 6 {
			k = 6
		}
		sx, sy := v.toScreen(l, lb.Pos.X, lb.Pos.Y)
		var g ebiten.GeoM
		g.Scale(k, -k)
		g.Rotate(-lb.RotDeg * math.Pi / 180)
		g.Translate(sx, sy)
		text.Draw(screen, lb.Text, f, &text.DrawOptions{
			GeoM:          g,
			LayoutOptions: text.LayoutOptions{SecondaryAlign: text.AlignCenter},
		})
	}
}

func (v *Viewer) drawHelp(screen *ebiten.Image) {
	lines := []string{
		"Podgląd DXF",
		"",
		"Przeciągnij pliki .dxf na to okno albo kliknij przycisk „+ Pliki”",
		"w pasku u góry, aby wybrać pliki w eksploratorze.",
		"",
		"Przyciskiem w pasku na dole okna dodasz pozycję „Podgląd DXF”",
		"do menu kontekstowego plików .dxf w Eksploratorze Windows",
		"(bez uprawnień administratora; usunięcie tym samym przyciskiem).",
		"",
		"Sterowanie: kółko = zoom, przeciąganie = przesuwanie, F = dopasuj widok,",
		"Tab / PgUp / PgDn = przełączanie zakładek.",
	}
	vh := float64(v.h)/2 - float64(len(lines))*9
	for i, s := range lines {
		text.Draw(screen, s, v.face13(), &text.DrawOptions{
			LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignStart, SecondaryAlign: text.AlignStart},
			GeoM:          v.tabGeoSimple(16, vh+float64(i)*18),
		})
	}
}

func (v *Viewer) tabGeoSimple(x, y float64) ebiten.GeoM {
	var g ebiten.GeoM
	g.Translate(x, y)
	return g
}

func (v *Viewer) drawStatus(screen *ebiten.Image, l *Loaded) {
	y := float64(v.h - statusH)
	vector.DrawFilledRect(screen, 0, float32(y), float32(v.w), statusH, statusBg, false)
	var s string
	switch {
	case l.Err != nil:
		s = "BŁĄD"
	case l.Doc == nil:
		s = "Brak pliku – uruchom program z plikami .dxf"
	default:
		name, _ := filepath.Abs(l.Path)
		s = fmt.Sprintf("%s   |   encje: %d   |   zoom: %.1f%%", name, len(l.Doc.Entities), l.Zoom*100)
	}
	text.Draw(screen, s, v.face13(), &text.DrawOptions{
		LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignStart, SecondaryAlign: text.AlignCenter},
		GeoM:          v.tabGeoSimple(10, y+statusH/2),
	})
	v.drawContextMenuButton(screen, y)
	v.drawToast(screen, y)
}

func (v *Viewer) drawContextMenuButton(screen *ebiten.Image, y float64) {
	f := v.face13()
	if f == nil {
		return
	}
	label := "Zainstaluj w menu kontekstowym"
	clr := color.RGBA{0x2f, 0x6f, 0xd0, 0xff}
	if v.menuInstalled {
		label = "Usuń z menu kontekstowego"
		clr = color.RGBA{0x5a, 0x62, 0x6e, 0xff}
	}
	w, _ := text.Measure(label, f, statusH)
	w += 40
	x := float64(v.w) - w - 12
	vector.DrawFilledRect(screen, float32(x), float32(y+4), float32(w), statusH-8, clr, false)
	text.Draw(screen, label, f, &text.DrawOptions{
		LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignCenter, SecondaryAlign: text.AlignCenter},
		GeoM:          v.tabGeo(x+w/2, y+statusH/2),
	})
	if v.menuInstalled {
		vector.DrawFilledCircle(screen, float32(x+12), float32(y+statusH/2), 3, color.RGBA{0x4c, 0xc3, 0x6a, 0xff}, true)
	}
	v.btnRect = [2]float64{x, x + w}
	v.btnRectOK = true
}

func (v *Viewer) drawToast(screen *ebiten.Image, statusY float64) {
	if v.toastFrames <= 0 || v.toast == "" {
		return
	}
	f := v.face13()
	if f == nil {
		return
	}
	w, h := text.Measure(v.toast, f, statusH)
	w += 32
	bx := (float64(v.w) - w) / 2
	by := statusY - h - 18
	vector.DrawFilledRect(screen, float32(bx), float32(by), float32(w), float32(h)+14, color.RGBA{0x26, 0x2b, 0x33, 0xf0}, true)
	vector.DrawFilledRect(screen, float32(bx), float32(by), 3, float32(h)+14, color.RGBA{0x4c, 0xc3, 0x6a, 0xff}, true)
	text.Draw(screen, v.toast, f, &text.DrawOptions{
		LayoutOptions: text.LayoutOptions{PrimaryAlign: text.AlignCenter, SecondaryAlign: text.AlignCenter},
		GeoM:          v.tabGeo(bx+w/2, by+(h+14)/2),
	})
}

func (v *Viewer) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

var _ ebiten.Game = (*Viewer)(nil)
