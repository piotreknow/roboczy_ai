using DxfLib;
using Label = System.Windows.Forms.Label;

namespace PodgladDXF;

/// <summary>Główne okno podglądu: zakładki plików, widok z zoom/pan,
/// przeciąganie plików, „+ Pliki” i instalacja menu kontekstowego.</summary>
internal sealed class MainForm : Form
{
    private sealed class LoadedDoc
    {
        public string Path = "";
        public DxfDoc? Doc;
        public string? Error;
        public bool Fitted;
        public double CamX, CamY, Zoom = 1;
    }

    private const int TabStripH = 30;
    private const int StatusH = 30;
    private const int FileBtnWidth = 90;

    private static readonly Color BgColor = Color.FromArgb(0x14, 0x16, 0x1A);
    private static readonly Color TabBg = Color.FromArgb(0x1E, 0x21, 0x27);
    private static readonly Color TabActiveBg = Color.FromArgb(0x33, 0x38, 0x42);
    private static readonly Color TextCol = Color.FromArgb(0xD8, 0xDC, 0xE2);
    private static readonly Color TextDim = Color.FromArgb(0x8A, 0x91, 0x9C);
    private static readonly Color Accent = Color.FromArgb(0x2F, 0x6F, 0xD0);
    private static readonly Color OkGreen = Color.FromArgb(0x4C, 0xC3, 0x6A);

    private readonly List<LoadedDoc> _docs = new();
    private int _active;
    private readonly Dictionary<(string, float), Font> _fontCache = new();
    private readonly Dictionary<Col, Pen> _penCache = new();
    private readonly Dictionary<Col, Brush> _brushCache = new();

    private readonly Panel _view;
    private readonly Panel _tabStrip;
    private readonly Label _status;
    private readonly Button _installButton;
    private readonly Label _toast;
    private readonly System.Windows.Forms.Timer _toastTimer;

    private bool _panning;
    private Point _panLast;
    private readonly List<(int x0, int x1)> _tabRects = new();

    private bool _menuInstalled;

    public MainForm(List<string> files)
    {
        Text = "Podgląd DXF";
        ClientSize = new Size(1280, 800);
        MinimumSize = new Size(640, 420);
        BackColor = BgColor;
        DoubleBuffered = true;
        KeyPreview = true;
        AllowDrop = true;

        _tabStrip = new Panel { Dock = DockStyle.Top, Height = TabStripH, BackColor = TabBg };
        _tabStrip.Paint += TabStrip_Paint;
        _tabStrip.MouseClick += TabStrip_MouseClick;

        var filesButton = new Button
        {
            Text = "+ Pliki",
            Bounds = new Rectangle(8, 4, FileBtnWidth, TabStripH - 8),
            FlatStyle = FlatStyle.Flat,
            BackColor = TabActiveBg,
            ForeColor = TextCol,
            TabStop = false,
        };
        filesButton.FlatAppearance.BorderColor = Color.FromArgb(0x4a, 0x50, 0x5a);
        filesButton.Click += (_, _) => PickFiles();
        _tabStrip.Controls.Add(filesButton);

        _status = new Label
        {
            Dock = DockStyle.Bottom,
            Height = StatusH,
            BackColor = TabBg,
            ForeColor = TextDim,
            TextAlign = ContentAlignment.MiddleLeft,
            Padding = new Padding(10, 0, 0, 0),
        };

        _installButton = new Button
        {
            Dock = DockStyle.Right,
            Width = 250,
            FlatStyle = FlatStyle.Flat,
            BackColor = Accent,
            ForeColor = Color.White,
            TabStop = false,
        };
        _installButton.FlatAppearance.BorderSize = 0;
        _installButton.Click += InstallButton_Click;

        var bottom = new Panel { Dock = DockStyle.Bottom, Height = StatusH, BackColor = TabBg };
        bottom.Controls.Add(_installButton);
        bottom.Controls.Add(_status);

        _toast = new Label
        {
            Visible = false,
            BackColor = Color.FromArgb(0xF0, 0x26, 0x2B, 0x33),
            ForeColor = TextCol,
            AutoSize = true,
            Padding = new Padding(10, 6, 10, 6),
        };
        _toastTimer = new System.Windows.Forms.Timer { Interval = 4000 };
        _toastTimer.Tick += (_, _) => { _toast.Visible = false; _toastTimer.Stop(); };

        _view = new DoubleBufferedPanel { Dock = DockStyle.Fill, BackColor = BgColor };
        _view.Paint += View_Paint;
        _view.MouseWheel += View_MouseWheel;
        _view.MouseDown += View_MouseDown;
        _view.MouseMove += View_MouseMove;
        _view.MouseUp += (_, _) => _panning = false;
        _view.DoubleClick += (_, _) => FitActive();
        _view.Resize += (_, _) => { if (_view.Handle != IntPtr.Zero) InvalidateView(); };
        _view.Controls.Add(_toast);

        Controls.Add(_view);
        Controls.Add(bottom);
        Controls.Add(_tabStrip);

        DragEnter += (_, e) =>
        {
            if (e.Data?.GetDataPresent(DataFormats.FileDrop) == true)
                e.Effect = DragDropEffects.Copy;
        };
        DragDrop += (_, e) =>
        {
            if (e.Data?.GetData(DataFormats.FileDrop) is string[] paths && paths.Length > 0)
                OpenFiles(paths);
        };

        KeyDown += Form_KeyDown;

        _menuInstalled = TryCheckInstalled();
        UpdateInstallButton();
        UpdateStatus();

        if (files.Count > 0)
            OpenFiles(files);
    }

    private static bool TryCheckInstalled()
    {
        try { return CtxMenu.IsInstalled(); }
        catch { return false; }
    }

    protected override void Dispose(bool disposing)
    {
        if (disposing)
        {
            _toastTimer.Dispose();
            foreach (var f in _fontCache.Values) f.Dispose();
            foreach (var p in _penCache.Values) p.Dispose();
            foreach (var b in _brushCache.Values) b.Dispose();
        }
        base.Dispose(disposing);
    }

    private LoadedDoc Active => _docs[Math.Min(_active, _docs.Count - 1)];

    private void OpenFiles(IEnumerable<string> paths)
    {
        int first = _docs.Count;
        foreach (var p in paths)
        {
            if (!string.Equals(Path.GetExtension(p), ".dxf", StringComparison.OrdinalIgnoreCase))
                continue;
            var doc = new LoadedDoc { Path = p };
            try
            {
                doc.Doc = DxfParser.ParseFile(p);
                doc.Error = null;
            }
            catch (Exception ex)
            {
                doc.Doc = null;
                doc.Error = ex.Message;
            }
            _docs.Add(doc);
        }
        if (_docs.Count == first)
        {
            ShowToast("Nie wybrano plików .dxf");
            return;
        }
        _active = first;
        FitActive();
        UpdateStatus();
        InvalidateView();
    }

    private void PickFiles()
    {
        using var dlg = new OpenFileDialog
        {
            Title = "Wybierz pliki DXF",
            Filter = "Pliki DXF|*.dxf;*.DXF|Wszystkie pliki|*.*",
            Multiselect = true,
            CheckFileExists = true,
        };
        if (dlg.ShowDialog(this) == DialogResult.OK && dlg.FileNames.Length > 0)
            OpenFiles(dlg.FileNames);
    }

    private void InstallButton_Click(object? sender, EventArgs e)
    {
        try
        {
            if (_menuInstalled)
            {
                CtxMenu.Uninstall();
                _menuInstalled = false;
                ShowToast("Usunięto wpis „Podgląd DXF” z menu kontekstowego");
            }
            else
            {
                CtxMenu.Install();
                _menuInstalled = true;
                ShowToast("Dodano „Podgląd DXF” do menu kontekstowego plików .dxf");
            }
        }
        catch (Exception ex)
        {
            ShowToast("Nie udało się: " + ex.Message);
        }
        UpdateInstallButton();
    }

    private void UpdateInstallButton()
    {
        _installButton.Text = _menuInstalled ? "Usuń z menu kontekstowego" : "Zainstaluj w menu kontekstowym";
        _installButton.BackColor = _menuInstalled ? Color.FromArgb(0x5A, 0x62, 0x6E) : Accent;
        _installButton.Width = 250;
    }

    private void ShowToast(string message)
    {
        _toast.Text = message;
        _toast.Visible = true;
        _toast.BringToFront();
        _toast.Left = Math.Max(8, (_view.Width - _toast.Width) / 2);
        _toast.Top = _view.Height - _toast.Height - 12;
        _toastTimer.Stop();
        _toastTimer.Start();
    }

    private void UpdateStatus()
    {
        var d = Active;
        string text;
        if (d.Error != null)
            text = "BŁĄD: " + d.Error;
        else if (d.Doc == null)
            text = "Przeciągnij pliki .dxf na okno albo kliknij „+ Pliki”";
        else
        {
            string name;
            try { name = System.IO.Path.GetFullPath(d.Path); }
            catch { name = d.Path; }
            text = $"{name}   |   encje: {d.Doc.Entities.Count}   |   zoom: {d.Zoom * 100:0}%";
        }
        _status.Text = text;
    }

    private void InvalidateView()
    {
        _view.Invalidate();
        UpdateStatus();
    }

    private void Form_KeyDown(object? sender, KeyEventArgs e)
    {
        switch (e.KeyCode)
        {
            case Keys.F or Keys.Home:
                FitActive();
                e.Handled = true;
                break;
            case Keys.Add or Keys.Oemplus:
                ZoomActive(1.25);
                e.Handled = true;
                break;
            case Keys.Subtract or Keys.OemMinus:
                ZoomActive(1 / 1.25);
                e.Handled = true;
                break;
            case Keys.Tab or Keys.PageDown:
                if (_docs.Count > 1)
                {
                    _active = (_active + 1) % _docs.Count;
                    FitIfNeeded();
                    InvalidateView();
                }
                e.Handled = true;
                break;
            case Keys.PageUp:
                if (_docs.Count > 1)
                {
                    _active = (_active - 1 + _docs.Count) % _docs.Count;
                    FitIfNeeded();
                    InvalidateView();
                }
                e.Handled = true;
                break;
        }
    }

    private void FitIfNeeded()
    {
        var d = Active;
        if (!d.Fitted && d.Doc != null) FitActive();
    }

    private void FitActive()
    {
        var d = Active;
        d.Fitted = true;
        if (d.Doc == null) { d.Zoom = 1; d.CamX = d.CamY = 0; return; }

        var bb = d.Doc.BBox;
        if (!bb.Valid) { d.Zoom = 1; d.CamX = d.CamY = 0; return; }

        double dx = bb.Max.X - bb.Min.X;
        double dy = bb.Max.Y - bb.Min.Y;
        double vw = Math.Max(1, _view.Width - 40);
        double vh = Math.Max(1, _view.Height - 40);
        double z = Math.Min(vw / dx, vh / dy);
        if (double.IsInfinity(z) || double.IsNaN(z)) z = 1;
        d.Zoom = Math.Clamp(z, 1e-9, 1e6);
        d.CamX = (bb.Min.X + bb.Max.X) / 2;
        d.CamY = (bb.Min.Y + bb.Max.Y) / 2;
        InvalidateView();
    }

    private void ZoomActive(double factor)
    {
        var d = Active;
        d.Zoom = Math.Clamp(d.Zoom * factor, 1e-9, 1e9);
        InvalidateView();
    }

    private (double wx, double wy) ToWorld(Point screen)
    {
        var d = Active;
        double wx = (screen.X - _view.Width / 2.0) / d.Zoom + d.CamX;
        double wy = d.CamY - (screen.Y - _view.Height / 2.0) / d.Zoom;
        return (wx, wy);
    }

    private PointF ToScreen(in Vec2 p)
    {
        var d = Active;
        return new PointF(
            (float)((p.X - d.CamX) * d.Zoom + _view.Width / 2.0),
            (float)(_view.Height / 2.0 - (p.Y - d.CamY) * d.Zoom));
    }

    private void View_MouseDown(object? sender, MouseEventArgs e)
    {
        if (e.Button is MouseButtons.Left or MouseButtons.Middle or MouseButtons.Right)
        {
            _panning = true;
            _panLast = e.Location;
        }
    }

    private void View_MouseMove(object? sender, MouseEventArgs e)
    {
        if (!_panning) return;
        var d = Active;
        d.CamX -= (e.X - _panLast.X) / d.Zoom;
        d.CamY += (e.Y - _panLast.Y) / d.Zoom;
        _panLast = e.Location;
        _view.Invalidate();
        UpdateStatus();
    }

    private void View_MouseWheel(object? sender, MouseEventArgs e)
    {
        var d = Active;
        if (d.Doc == null) return;
        double factor = Math.Pow(1.15, Math.Sign(e.Delta) * Math.Max(1, Math.Abs(e.Delta) / 120));
        var (wx0, wy0) = ToWorld(e.Location);
        d.Zoom = Math.Clamp(d.Zoom * factor, 1e-9, 1e9);
        var (wx1, wy1) = ToWorld(e.Location);
        d.CamX += wx0 - wx1;
        d.CamY += wy0 - wy1;
        _view.Invalidate();
        UpdateStatus();
    }

    private void TabStrip_MouseClick(object? sender, MouseEventArgs e)
    {
        for (int i = 0; i < _tabRects.Count; i++)
        {
            if (e.X >= _tabRects[i].x0 && e.X < _tabRects[i].x1)
            {
                _active = i;
                FitIfNeeded();
                InvalidateView();
                return;
            }
        }
    }

    private void TabStrip_Paint(object? sender, PaintEventArgs e)
    {
        var g = e.Graphics;
        g.Clear(TabBg);
        _tabRects.Clear();
        int x = 8 + FileBtnWidth + 16;
        for (int i = 0; i < _docs.Count; i++)
        {
            var d = _docs[i];
            string name = (d.Error != null ? "! " : "") + System.IO.Path.GetFileName(d.Path);
            var size = TextRenderer.MeasureText(name, Font);
            int w = size.Width + 24;
            using (var b = new SolidBrush(i == _active ? TabActiveBg : TabBg))
                g.FillRectangle(b, x, 3, w, TabStripH - 6);
            TextRenderer.DrawText(g, name, Font,
                new Rectangle(x, 3, w, TabStripH - 6),
                i == _active ? TextCol : TextDim,
                TextFormatFlags.HorizontalCenter | TextFormatFlags.VerticalCenter);
            _tabRects.Add((x, x + w));
            x += w + 4;
            if (x > _tabStrip.Width) break;
        }
    }

    private Font FontFor(float sizePx)
    {
        float emSize = sizePx * 72f / 96f;
        var key = ("base", emSize);
        if (!_fontCache.TryGetValue(key, out var f))
        {
            f = new Font("Segoe UI", emSize, FontStyle.Regular, GraphicsUnit.Point);
            _fontCache[key] = f;
        }
        return f;
    }

    private Pen PenFor(Col c)
    {
        if (!_penCache.TryGetValue(c, out var pen))
        {
            var color = VisibleColor(c);
            pen = new Pen(color, 1.5f);
            _penCache[c] = pen;
        }
        return pen;
    }

    private Brush BrushFor(Col c)
    {
        if (!_brushCache.TryGetValue(c, out var brush))
        {
            brush = new SolidBrush(VisibleColor(c));
            _brushCache[c] = brush;
        }
        return brush;
    }

    private static Color VisibleColor(Col c) =>
        c.R + c.G + c.B < 90 ? Color.FromArgb(200, 200, 200) : Color.FromArgb(c.R, c.G, c.B);

    private void View_Paint(object? sender, PaintEventArgs e)
    {
        var g = e.Graphics;
        g.SmoothingMode = System.Drawing.Drawing2D.SmoothingMode.AntiAlias;
        var d = Active;

        if (d.Doc == null && d.Error == null)
        {
            DrawHelp(g);
            return;
        }
        if (d.Error != null)
        {
            DrawCentered(g, "Nie udało się wczytać pliku: " + d.Error, Font, TextCol);
            return;
        }
        if (!d.Fitted) FitActive();

        double zoom = d.Zoom;
        var viewRect = new BBox();
        viewRect.Add(new Vec2(ToWorld(Point.Empty).wx, ToWorld(new Point(_view.Width, _view.Height)).wy));
        viewRect.Add(new Vec2(ToWorld(new Point(_view.Width, 0)).wx, ToWorld(new Point(0, _view.Height)).wy));

        g.ResetTransform();
        g.TranslateTransform(_view.Width / 2f, _view.Height / 2f);
        g.ScaleTransform((float)zoom, -(float)zoom);
        g.TranslateTransform((float)-d.CamX, (float)-d.CamY);

        float penWidth = 1.5f / (float)zoom;
        var visibleEntities = 0;
        foreach (var ent in d.Doc.Entities)
        {
            if (!ent.BBox.Intersects(viewRect)) continue;
            visibleEntities++;
            var pen = PenFor(ent.Color);
            pen.Width = penWidth;
            foreach (var s in ent.Segs)
            {
                if (s.P1.Equals(s.P2))
                {
                    float r = 1.6f / (float)zoom;
                    g.FillEllipse(BrushFor(ent.Color), (float)s.P1.X - r, (float)s.P1.Y - r, 2 * r, 2 * r);
                }
                else
                {
                    g.DrawLine(pen, (float)s.P1.X, (float)s.P1.Y, (float)s.P2.X, (float)s.P2.Y);
                }
            }
            if (ent.Tris.Count > 0)
            {
                var brush = BrushFor(ent.Color);
                foreach (var t in ent.Tris)
                {
                    g.FillPolygon(brush, new[]
                    {
                        new PointF((float)t.P1.X, (float)t.P1.Y),
                        new PointF((float)t.P2.X, (float)t.P2.Y),
                        new PointF((float)t.P3.X, (float)t.P3.Y),
                    });
                }
            }
        }

        g.ResetTransform();
        foreach (var ent in d.Doc.Entities)
        {
            if (!ent.BBox.Intersects(viewRect)) continue;
            foreach (var label in ent.Labels)
            {
                var sp = ToScreen(label.Pos);
                float sizePx = (float)Math.Clamp(label.Height * zoom, 6, 48);
                var font = FontFor(sizePx);
                var state = g.Save();
                g.TranslateTransform(sp.X, sp.Y);
                g.RotateTransform((float)-label.RotDeg);
                DrawCentered(g, label.Text, font, VisibleColor(ent.Color));
                g.Restore(state);
            }
        }
    }

    private void DrawHelp(Graphics g)
    {
        string[] lines =
        {
            "Podgląd DXF",
            "",
            "Przeciągnij pliki .dxf na to okno albo kliknij przycisk „+ Pliki”",
            "w pasku u góry, aby wybrać pliki w eksploratorze.",
            "",
            "Przyciskiem w pasku na dole dodasz pozycję „Podgląd DXF”",
            "do menu kontekstowego plików .dxf w Eksploratorze Windows",
            "(bez uprawnień administratora; usunięcie tym samym przyciskiem).",
            "",
            "Sterowanie: kółko = zoom, przeciąganie = przesuwanie, F = dopasuj widok,",
            "Tab / PgUp / PgDn = przełączanie zakładek.",
        };
        float y = _view.Height / 2f - lines.Length * 9f;
        foreach (var line in lines)
        {
            TextRenderer.DrawText(g, line, Font, new Point(16, (int)y), TextCol);
            y += 18;
        }
    }

    private void DrawCentered(Graphics g, string text, Font font, Color color)
    {
        using var fmt = new StringFormat
        {
            Alignment = StringAlignment.Center,
            LineAlignment = StringAlignment.Center,
        };
        using var brush = new SolidBrush(color);
        g.DrawString(text, font, brush, 0, 0, fmt);
    }

    private sealed class DoubleBufferedPanel : Panel
    {
        public DoubleBufferedPanel()
        {
            DoubleBuffered = true;
            SetStyle(ControlStyles.AllPaintingInWmPaint | ControlStyles.UserPaint | ControlStyles.OptimizedDoubleBuffer, true);
        }
    }
}
