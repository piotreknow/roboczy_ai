namespace DxfLib;

/// <summary>Prosty, szybki parser plików ASCII DXF (R12–R2018).
/// Spłaszcza geometrię do odcinków, trójkątów i etykiet.</summary>
public static class DxfParser
{
    private const int MaxDepth = 16;
    private const double MaxDouble = 1e308;

    public static DxfDoc ParseFile(string path)
    {
        using var fs = File.OpenRead(path);
        return Parse(fs);
    }

    public static DxfDoc Parse(Stream stream)
    {
        var ps = ReadPairs(stream);
        if (ps.Count < 2)
            throw new InvalidDataException("Plik nie wygląda na DXF");
        var doc = new DxfDoc();

        int i = 0;
        while (i < ps.Count)
        {
            if (ps[i].Code != 0 || !ps[i].Key.Equals("SECTION", StringComparison.OrdinalIgnoreCase))
            {
                i++;
                continue;
            }
            string name = "";
            if (i + 1 < ps.Count && ps[i + 1].Code == 2)
                name = ps[i + 1].Key.ToUpperInvariant();
            int j = i + 2;
            while (j < ps.Count && !(ps[j].Code == 0 && ps[j].Key.Equals("ENDSEC", StringComparison.OrdinalIgnoreCase)))
                j++;
            var sec = ps.GetRange(i + 2, j - (i + 2));
            switch (name)
            {
                case "TABLES": ParseTables(doc, sec); break;
                case "BLOCKS": ParseBlocks(doc, sec); break;
                case "ENTITIES": ParseSection(doc, sec, Mat2.Identity, 0, new Col(255, 255, 255)); break;
            }
            i = j + 1;
        }

        ComputeDocBBox(doc);
        return doc;
    }

    private static List<DxfPair> ReadPairs(Stream stream)
    {
        using var ms = new MemoryStream();
        stream.CopyTo(ms);
        var bytes = ms.ToArray();

        if (bytes.Length >= 18 && System.Text.Encoding.ASCII.GetString(bytes, 0, 18).StartsWith("AutoCAD Binary DXF"))
            throw new InvalidDataException("Plik jest w formacie binarnym DXF (zapisz jako ASCII DXF)");

        string text;
        try
        {
            text = new System.Text.UTF8Encoding(false, true).GetString(bytes);
        }
        catch (System.Text.DecoderFallbackException)
        {
            System.Text.Encoding.RegisterProvider(System.Text.CodePagesEncodingProvider.Instance);
            text = System.Text.Encoding.GetEncoding(1250).GetString(bytes);
        }

        var ps = new List<DxfPair>();
        var lines = text.Split('\n');
        int k = 0;
        while (k < lines.Length)
        {
            var codeLine = lines[k].Trim();
            if (codeLine.Length == 0) { k++; continue; }
            if (!int.TryParse(codeLine, out int code)) { k++; continue; }
            k++;
            if (k >= lines.Length) break;
            var val = lines[k].TrimEnd('\r', '\n');
            k++;
            ps.Add(new DxfPair(code, val));
        }
        return ps;
    }

    private static void ParseTables(DxfDoc doc, List<DxfPair> sec)
    {
        for (int i = 0; i < sec.Count; i++)
        {
            if (sec[i].Code != 0 || !sec[i].Key.Equals("LAYER", StringComparison.OrdinalIgnoreCase))
                continue;
            var layer = new DxfLayer();
            for (int j = i + 1; j < sec.Count && sec[j].Code != 0; j++)
            {
                switch (sec[j].Code)
                {
                    case 2: layer.Name = sec[j].Key; break;
                    case 62:
                        int v = (int)sec[j].Num;
                        layer.ColorIdx = v;
                        if (v < 0) layer.Off = true;
                        break;
                    case 420:
                        layer.TrueCol = (uint)sec[j].Num;
                        layer.HasTrue = true;
                        break;
                }
            }
            if (layer.Name != "")
                doc.Layers[layer.Name] = layer;
        }
    }

    private static void ParseBlocks(DxfDoc doc, List<DxfPair> sec)
    {
        for (int i = 0; i < sec.Count; i++)
        {
            if (sec[i].Code != 0 || !sec[i].Key.Equals("BLOCK", StringComparison.OrdinalIgnoreCase))
                continue;
            var block = new DxfBlock();
            int j = i + 1;
            for (; j < sec.Count && sec[j].Code != 0; j++)
            {
                switch (sec[j].Code)
                {
                    case 2: block.Name = sec[j].Key; break;
                    case 10: block.Base = block.Base with { X = sec[j].Num }; break;
                    case 20: block.Base = block.Base with { Y = sec[j].Num }; break;
                }
            }
            (block.RawEnts, _) = SplitEntities(sec, j, "ENDBLK");
            if (block.Name != "")
                doc.Blocks[block.Name] = block;
            i = j;
        }
    }

    private static (List<DxfRawEntity>, string) SplitEntities(List<DxfPair> sec, int start, string stop)
    {
        var list = new List<DxfRawEntity>();
        string last = "";
        int i = start;
        while (i < sec.Count)
        {
            if (sec[i].Code != 0) { i++; continue; }
            string key = sec[i].Key.ToUpperInvariant();
            if (key == "ENDSEC") break;
            if (key == stop) return (list, key);
            if (key is "VERTEX" or "SEQEND") { i++; continue; }
            int j = i + 1;
            while (j < sec.Count && sec[j].Code != 0) j++;
            list.Add(new DxfRawEntity { Type = key, Ps = sec.GetRange(i + 1, j - i - 1) });
            i = j;
        }
        return (list, last);
    }

    private static void ParseSection(DxfDoc doc, List<DxfPair> sec, Mat2 m, int depth, Col inherited)
    {
        if (depth > MaxDepth) return;
        int i = 0;
        while (i < sec.Count)
        {
            if (sec[i].Code != 0) { i++; continue; }
            string key = sec[i].Key.ToUpperInvariant();
            int j = i + 1;
            while (j < sec.Count && sec[j].Code != 0) j++;
            var raw = new DxfRawEntity { Type = key, Ps = sec.GetRange(i + 1, j - i - 1) };

            if (key == "POLYLINE")
            {
                var verts = new List<DxfRawEntity>();
                int k = j;
                bool done = false;
                while (k < sec.Count && !done)
                {
                    if (sec[k].Code != 0) { k++; continue; }
                    string vk = sec[k].Key.ToUpperInvariant();
                    if (vk == "SEQEND")
                    {
                        int l = k + 1;
                        while (l < sec.Count && sec[l].Code != 0) l++;
                        k = l;
                        break;
                    }
                    if (vk != "VERTEX") break;
                    int l2 = k + 1;
                    while (l2 < sec.Count && sec[l2].Code != 0) l2++;
                    verts.Add(new DxfRawEntity { Type = "VERTEX", Ps = sec.GetRange(k + 1, l2 - k - 1) });
                    k = l2;
                    done = k >= sec.Count;
                }
                BuildPolyline(doc, raw, verts, m, depth);
                i = k;
                continue;
            }
            if (key is "ENDSEC" or "ENDBLK" or "BLOCK") { i = j; continue; }

            BuildEntity(doc, raw, m, depth, inherited);
            i = j;
        }
    }

    private static Col ResolveColor(DxfDoc doc, DxfRawEntity e, string layerName, Col inherited)
    {
        foreach (var p in e.Ps)
            if (p.Code == 420) return Aci.TrueColor((uint)p.Num);
        foreach (var p in e.Ps)
        {
            if (p.Code == 62)
            {
                int v = (int)p.Num;
                if (v == 0) return inherited;
                return Aci.ColorAci(Math.Abs(v));
            }
        }
        if (doc.Layers.TryGetValue(layerName, out var layer))
        {
            if (layer.HasTrue) return Aci.TrueColor(layer.TrueCol);
            if (layer.ColorIdx > 0) return Aci.ColorAci(layer.ColorIdx);
            if (layer.ColorIdx < 0) return Aci.ColorAci(-layer.ColorIdx);
        }
        return inherited;
    }

    private static void BuildEntity(DxfDoc doc, DxfRawEntity e, Mat2 m, int depth, Col inherited)
    {
        string layer = e.S(8, "0");
        var col = ResolveColor(doc, e, layer, inherited);
        var ent = new DxfEntity { Type = e.Type, Layer = layer, Color = col };

        switch (e.Type)
        {
            case "INSERT":
                ExpandInsert(doc, e, m, depth, col, ent);
                if (ent.GeometryCount == 0) return;
                break;

            case "LINE":
                AddSeg(ent, m, Vec(e, 10, 20), Vec(e, 11, 21));
                break;

            case "POINT":
                AddSeg(ent, m, Vec(e, 10, 20), Vec(e, 10, 20));
                break;

            case "CIRCLE":
                FlattenArc(ent.Segs, m.Apply(Vec(e, 10, 20)), e.F(40, 0) * m.ScaleFactor(), 0, 2 * Math.PI);
                break;

            case "ARC":
            {
                var c = m.Apply(Vec(e, 10, 20));
                double r = e.F(40, 0) * m.ScaleFactor();
                double a0 = Rad(e.F(50, 0));
                double a1 = Rad(e.F(51, 0));
                double sweep = a1 - a0;
                while (sweep <= 0) sweep += 2 * Math.PI;
                if (Math.Abs(sweep - 2 * Math.PI) < 1e-9)
                    FlattenArc(ent.Segs, c, r, a0, 2 * Math.PI);
                else
                    FlattenArc(ent.Segs, c, r, a0, sweep);
                break;
            }

            case "ELLIPSE":
                BuildEllipse(doc, e, m, ent);
                break;

            case "LWPOLYLINE":
                BuildLwPolyline(e, m, ent);
                break;

            case "SPLINE":
                BuildSpline(e, m, ent);
                break;

            case "LEADER":
                BuildLwPolyline(e, m, ent);
                break;

            case "SOLID" or "TRACE":
                BuildQuad(e, m, ent, solidOrder: true);
                break;

            case "3DFACE":
                BuildQuad(e, m, ent, solidOrder: false);
                break;

            case "TEXT" or "MTEXT":
                BuildText(e, m, ent);
                break;

            default:
                return;
        }

        ComputeEntityBBox(ent);
        if (ent.GeometryCount > 0)
            doc.Entities.Add(ent);
    }

    private static Vec2 Vec(DxfRawEntity e, int cx, int cy) => new(e.F(cx, 0), e.F(cy, 0));

    private static void AddSeg(DxfEntity ent, Mat2 m, Vec2 p1, Vec2 p2) =>
        ent.Segs.Add(new Seg(m.Apply(p1), m.Apply(p2)));

    private static void ExpandInsert(DxfDoc doc, DxfRawEntity e, Mat2 m, int depth, Col col, DxfEntity ent)
    {
        string name = e.S(2, "").ToUpperInvariant();
        if (!doc.Blocks.TryGetValue(name, out var block) || depth >= MaxDepth)
            return;

        var ip = Vec(e, 10, 20);
        double sx = e.F(41, 1); if (sx == 0) sx = 1;
        double sy = e.F(42, 1); if (sy == 0) sy = 1;
        double rot = Rad(e.F(50, 0));

        var mi = Mat2.Translate(ip.X, ip.Y)
            .Mul(Mat2.Rotate(rot))
            .Mul(Mat2.Scale(sx, sy))
            .Mul(m);

        int ncol = (int)e.F(70, 0); if (ncol < 1) ncol = 1;
        int nrow = (int)e.F(71, 0); if (nrow < 1) nrow = 1;
        double csx = e.F(44, 0);
        double rsy = e.F(45, 0);
        if ((long)ncol * nrow > 1000) { ncol = 1; nrow = 1; }

        for (int r = 0; r < nrow; r++)
        {
            for (int c = 0; c < ncol; c++)
            {
                var mt = Mat2.Translate(-block.Base.X + csx * c, -block.Base.Y + rsy * r).Mul(mi);
                BuildBlockEnts(doc, block.RawEnts, mt, depth + 1, col, ent);
            }
        }
    }

    private static void BuildBlockEnts(DxfDoc doc, List<DxfRawEntity> ents, Mat2 m, int depth, Col col, DxfEntity ent)
    {
        if (depth > MaxDepth) return;
        foreach (var re in ents)
        {
            switch (re.Type)
            {
                case "INSERT":
                    ExpandInsert(doc, re, m, depth, col, ent);
                    break;
                case "LINE":
                    ent.Segs.Add(new Seg(m.Apply(Vec(re, 10, 20)), m.Apply(Vec(re, 11, 21))));
                    break;
                case "POINT":
                {
                    var p = m.Apply(Vec(re, 10, 20));
                    ent.Segs.Add(new Seg(p, p));
                    break;
                }
                case "CIRCLE":
                    FlattenArc(ent.Segs, m.Apply(Vec(re, 10, 20)), re.F(40, 0) * m.ScaleFactor(), 0, 2 * Math.PI);
                    break;
                case "ARC":
                {
                    var c = m.Apply(Vec(re, 10, 20));
                    double a0 = Rad(re.F(50, 0));
                    double a1 = Rad(re.F(51, 0));
                    double sweep = a1 - a0;
                    while (sweep <= 0) sweep += 2 * Math.PI;
                    FlattenArc(ent.Segs, c, re.F(40, 0) * m.ScaleFactor(), a0, sweep);
                    break;
                }
                case "ELLIPSE":
                {
                    var sub = new DxfEntity();
                    BuildEllipse(doc, re, m, sub);
                    ent.Segs.AddRange(sub.Segs);
                    break;
                }
                case "LWPOLYLINE" or "LEADER":
                    BuildLwPolyline(re, m, ent);
                    break;
                case "SPLINE":
                {
                    var sub = new DxfEntity();
                    BuildSpline(re, m, sub);
                    ent.Segs.AddRange(sub.Segs);
                    break;
                }
                case "SOLID" or "TRACE":
                {
                    var sub = new DxfEntity();
                    BuildQuad(re, m, sub, solidOrder: true);
                    ent.Tris.AddRange(sub.Tris);
                    break;
                }
                case "3DFACE":
                {
                    var sub = new DxfEntity();
                    BuildQuad(re, m, sub, solidOrder: false);
                    ent.Tris.AddRange(sub.Tris);
                    break;
                }
                case "TEXT" or "MTEXT":
                {
                    var sub = new DxfEntity();
                    BuildText(re, m, sub);
                    ent.Labels.AddRange(sub.Labels);
                    break;
                }
            }
        }
    }

    private static void BuildPolyline(DxfDoc doc, DxfRawEntity e, List<DxfRawEntity> verts, Mat2 m, int depth)
    {
        string layer = e.S(8, "0");
        var col = ResolveColor(doc, e, layer, new Col(255, 255, 255));
        var ent = new DxfEntity { Type = "POLYLINE", Layer = layer, Color = col };
        bool closed = ((int)e.F(70, 0) & 1) == 1;

        var pts = new List<Vec2>();
        var bulges = new List<double>();
        foreach (var v in verts)
        {
            int vf = (int)v.F(70, 0);
            if ((vf & 128) != 0 && (vf & 64) != 0) continue;
            pts.Add(Vec(v, 10, 20));
            bulges.Add(v.F(42, 0));
        }
        AddPath(ent.Segs, pts, bulges, closed, m);
        ComputeEntityBBox(ent);
        if (ent.Segs.Count > 0)
            doc.Entities.Add(ent);
    }

    private static void BuildLwPolyline(DxfRawEntity e, Mat2 m, DxfEntity ent)
    {
        var pts = new List<Vec2>();
        var bulges = new List<double>();
        double pendingX = 0;
        bool hasX = false;
        bool closed = false;

        foreach (var p in e.Ps)
        {
            switch (p.Code)
            {
                case 70: closed = ((int)p.Num & 1) == 1; break;
                case 10: pendingX = p.Num; hasX = true; break;
                case 20:
                    if (hasX)
                    {
                        pts.Add(new Vec2(pendingX, p.Num));
                        bulges.Add(0);
                        hasX = false;
                    }
                    break;
                case 42:
                    if (bulges.Count > 0) bulges[^1] = p.Num;
                    break;
            }
        }
        AddPath(ent.Segs, pts, bulges, closed, m);
    }

    private static void AddPath(List<Seg> outSegs, List<Vec2> pts, List<double> bulges, bool closed, Mat2 m)
    {
        int n = pts.Count;
        if (n == 0) return;

        void Emit(Vec2 p1, Vec2 p2, double b)
        {
            var w1 = m.Apply(p1);
            var w2 = m.Apply(p2);
            if (b != 0) BulgeSegsCore(outSegs, w1, w2, b);
            else outSegs.Add(new Seg(w1, w2));
        }

        for (int i = 0; i < n - 1; i++)
        {
            double b = i < bulges.Count ? bulges[i] : 0;
            Emit(pts[i], pts[i + 1], b);
        }
        if (closed && n > 1)
        {
            double b = bulges.Count >= n ? bulges[n - 1] : 0;
            Emit(pts[n - 1], pts[0], b);
        }
    }

    private static void BuildEllipse(DxfDoc doc, DxfRawEntity e, Mat2 m, DxfEntity ent)
    {
        var c = Vec(e, 10, 20);
        var maj = Vec(e, 11, 21);
        double ratio = e.F(40, 1);
        if (ratio <= 0) ratio = 1;
        double t0 = e.F(41, 0);
        double t1 = e.F(42, 2 * Math.PI);
        if (t1 <= t0) t1 += 2 * Math.PI;

        double ma = maj.Length;
        if (ma == 0) return;
        double mi = ma * ratio;
        double axisAngle = Math.Atan2(maj.Y, maj.X);
        double scale = m.ScaleFactor();
        ma *= scale;
        mi *= scale;
        var cw = m.Apply(c);

        int n = SegsFor(Math.Max(ma, mi), t1 - t0);
        var prev = EllipticalPoint(cw, axisAngle, ma, mi, t0);
        for (int k = 1; k <= n; k++)
        {
            double t = t0 + (t1 - t0) * k / n;
            var p = EllipticalPoint(cw, axisAngle, ma, mi, t);
            ent.Segs.Add(new Seg(prev, p));
            prev = p;
        }
    }

    private static Vec2 EllipticalPoint(Vec2 c, double axisAngle, double a, double b, double t)
    {
        double ca = Math.Cos(axisAngle), sa = Math.Sin(axisAngle);
        double x = a * Math.Cos(t);
        double y = b * Math.Sin(t);
        return new Vec2(c.X + ca * x - sa * y, c.Y + sa * x + ca * y);
    }

    private static void BuildSpline(DxfRawEntity e, Mat2 m, DxfEntity ent)
    {
        var ctrl = new List<Vec2>();
        var knots = new List<double>();
        int degree = (int)e.F(71, 3);
        if (degree < 1) degree = 3;

        foreach (var p in e.Ps)
        {
            switch (p.Code)
            {
                case 10: ctrl.Add(new Vec2(p.Num, 0)); break;
                case 20:
                    if (ctrl.Count > 0) ctrl[^1] = ctrl[^1] with { Y = p.Num };
                    break;
                case 40: knots.Add(p.Num); break;
            }
        }
        if (ctrl.Count < 2) return;

        List<Vec2> pts;
        if (knots.Count >= ctrl.Count + degree + 1)
        {
            int n = Math.Clamp(12 * ctrl.Count, 32, 4000);
            double ta = knots[degree];
            double tb = knots[ctrl.Count];
            pts = new List<Vec2>(n + 1);
            for (int k = 0; k <= n; k++)
            {
                double t = ta + (tb - ta) * k / n;
                pts.Add(DeBoor(ctrl, knots, degree, t));
            }
        }
        else
        {
            pts = ctrl;
        }

        for (int i = 0; i + 1 < pts.Count; i++)
            ent.Segs.Add(new Seg(m.Apply(pts[i]), m.Apply(pts[i + 1])));
    }

    private static Vec2 DeBoor(List<Vec2> ctrl, List<double> knots, int degree, double t)
    {
        int n = ctrl.Count;
        int k = degree;
        while (k < n - 1 && t >= knots[k + 1]) k++;
        k = Math.Min(k + degree, n - 1);

        var d = new Vec2[degree + 1];
        for (int j = 0; j <= degree; j++)
            d[j] = ctrl[Math.Clamp(k - degree + j, 0, n - 1)];

        for (int r = 1; r <= degree; r++)
        {
            for (int j = degree; j >= r; j--)
            {
                int i = Math.Max(0, k - degree + j);
                int lo = Math.Min(i, knots.Count - 1);
                int hi = Math.Min(i + degree - r + 1, knots.Count - 1);
                double denom = knots[hi] - knots[lo];
                double a = denom != 0 ? (t - knots[lo]) / denom : 0;
                d[j] = new Vec2(d[j - 1].X + a * (d[j].X - d[j - 1].X),
                                d[j - 1].Y + a * (d[j].Y - d[j - 1].Y));
            }
        }
        return d[degree];
    }

    private static void BuildQuad(DxfRawEntity e, Mat2 m, DxfEntity ent, bool solidOrder)
    {
        var p = new Vec2[4];
        for (int i = 0; i < 4; i++)
        {
            double x = e.F(10 + i, 0);
            double y = e.F(20 + i, 0);
            if (i == 3 && (e.F(13, MaxDouble) == MaxDouble || e.F(23, MaxDouble) == MaxDouble))
            {
                x = p[2].X;
                y = p[2].Y;
            }
            p[i] = m.Apply(new Vec2(x, y));
        }
        if (solidOrder)
            ent.Tris.AddRange(new[] { new Tri(p[0], p[1], p[3]), new Tri(p[0], p[3], p[2]) });
        else
            ent.Tris.AddRange(new[] { new Tri(p[0], p[1], p[2]), new Tri(p[0], p[2], p[3]) });
    }

    private static void BuildText(DxfRawEntity e, Mat2 m, DxfEntity ent)
    {
        string txt = e.S(1, "");
        if (e.Type == "MTEXT")
        {
            var chunks = new System.Text.StringBuilder();
            foreach (var p in e.Ps)
                if (p.Code == 3) chunks.Append(p.Str);
            if (chunks.Length > 0) txt = chunks.ToString() + txt;
        }
        txt = CleanMText(txt);
        if (string.IsNullOrWhiteSpace(txt)) return;

        double h = e.F(40, 2.5);
        if (h <= 0) h = 2.5;

        int halign = (int)e.F(72, 0);
        int valign = (int)e.F(73, 0);
        double x = e.F(10, 0);
        double y = e.F(20, 0);
        if (e.Type != "MTEXT" && (halign != 0 || valign != 0))
        {
            double ax = e.F(11, 0), ay = e.F(21, 0);
            if (ax != 0 || ay != 0) { x = ax; y = ay; }
        }

        var pos = m.Apply(new Vec2(x, y));
        ent.Labels.Add(new Label(pos, txt, h * m.ScaleFactor(), e.F(50, 0)));
    }

    private static string CleanMText(string s)
    {
        var b = new System.Text.StringBuilder();
        for (int i = 0; i < s.Length; i++)
        {
            char c = s[i];
            if (c is '{' or '}') continue;
            if (c == '\\')
            {
                if (i + 1 >= s.Length) break;
                char n = s[i + 1];
                switch (n)
                {
                    case 'P': b.Append('\n'); i++; break;
                    case '~': b.Append(' '); i++; break;
                    case '\\': b.Append('\\'); i++; break;
                    default:
                        int j = s.IndexOf(';', i + 1);
                        i = j >= 0 ? j : s.Length - 1;
                        break;
                }
            }
            else b.Append(c);
        }
        return b.ToString();
    }

    private static void ComputeEntityBBox(DxfEntity e)
    {
        foreach (var s in e.Segs) { e.BBox.Add(s.P1); e.BBox.Add(s.P2); }
        foreach (var t in e.Tris) { e.BBox.Add(t.P1); e.BBox.Add(t.P2); e.BBox.Add(t.P3); }
        foreach (var l in e.Labels) e.BBox.Add(l.Pos);
        if (e.BBox.Valid) return;
        e.BBox = default;
    }

    private static void ComputeDocBBox(DxfDoc doc)
    {
        foreach (var e in doc.Entities)
        {
            if (e.GeometryCount == 0 || !e.BBox.Valid) continue;
            doc.BBox.Add(e.BBox.Min);
            doc.BBox.Add(e.BBox.Max);
        }
    }

    private static double Rad(double deg) => deg * Math.PI / 180;

    private static int SegsFor(double r, double sweep)
    {
        if (r <= 0) return 1;
        int n = (int)(Math.Abs(sweep) / 0.03);
        return Math.Clamp(n, 8, 2048);
    }

    private static void FlattenArc(List<Seg> outSegs, Vec2 c, double r, double a0, double sweep)
    {
        int n = SegsFor(r, sweep);
        double px = c.X + r * Math.Cos(a0);
        double py = c.Y + r * Math.Sin(a0);
        for (int k = 1; k <= n; k++)
        {
            double a = a0 + sweep * k / n;
            double x = c.X + r * Math.Cos(a);
            double y = c.Y + r * Math.Sin(a);
            outSegs.Add(new Seg(new Vec2(px, py), new Vec2(x, y)));
            px = x; py = y;
        }
    }

    internal static void BulgeSegsForTests(List<Seg> outSegs, Vec2 p1, Vec2 p2, double b) => BulgeSegsCore(outSegs, p1, p2, b);

    private static void BulgeSegsCore(List<Seg> outSegs, Vec2 p1, Vec2 p2, double b)
    {
        double chord = (p2 - p1).Length;
        if (chord == 0) return;

        double theta = 4 * Math.Atan(b);
        double r = chord / (2 * Math.Abs(Math.Sin(theta / 2)));
        if (double.IsNaN(r) || double.IsInfinity(r))
        {
            outSegs.Add(new Seg(p1, p2));
            return;
        }
        double ap = Math.Sqrt(Math.Max(0, r * r - chord * chord / 4));
        var u = new Vec2((p2.X - p1.X) / chord, (p2.Y - p1.Y) / chord);
        var mid = new Vec2((p1.X + p2.X) / 2, (p1.Y + p2.Y) / 2);
        var nrm = new Vec2(-u.Y, u.X);
        var c = b > 0
            ? new Vec2(mid.X + nrm.X * ap, mid.Y + nrm.Y * ap)
            : new Vec2(mid.X - nrm.X * ap, mid.Y - nrm.Y * ap);

        double a0 = Math.Atan2(p1.Y - c.Y, p1.X - c.X);
        FlattenArc(outSegs, c, r, a0, theta);
    }
}
