using DxfLib;
using Xunit;

namespace DxfLib.Tests;

public class ParserTests
{
    private static DxfDoc ParseSample()
    {
        var path = Path.Combine(AppContext.BaseDirectory, "TestData", "sample.dxf");
        return DxfParser.ParseFile(path);
    }

    [Fact]
    public void ParsesLayers()
    {
        var doc = ParseSample();
        Assert.Equal(2, doc.Layers.Count);
        Assert.True(doc.Layers.TryGetValue("OBIEKTY", out var l));
        Assert.Equal(1, l!.ColorIdx);
    }

    [Fact]
    public void ParsesEntityTypes()
    {
        var doc = ParseSample();
        var types = doc.Entities.GroupBy(e => e.Type).ToDictionary(g => g.Key, g => g.Count());
        var want = new Dictionary<string, int>
        {
            ["LINE"] = 1,
            ["CIRCLE"] = 1,
            ["INSERT"] = 1,
            ["LWPOLYLINE"] = 1,
            ["ARC"] = 1,
            ["ELLIPSE"] = 1,
            ["TEXT"] = 1,
            ["MTEXT"] = 1,
            ["SOLID"] = 1,
            ["SPLINE"] = 1,
        };
        foreach (var (type, n) in want)
            Assert.True(types.TryGetValue(type, out var got) && got == n,
                $"{type}: oczekiwano {n}, jest {(types.TryGetValue(type, out var g) ? g : 0)}");
    }

    [Fact]
    public void ResolvesEntityColors()
    {
        var doc = ParseSample();
        Assert.Contains(doc.Entities, e => e.Type == "CIRCLE" && e.Color.G == 255);
        Assert.Contains(doc.Entities, e => e.Type == "LINE" && e.Color.R == 255);
    }

    [Fact]
    public void ExpandsInsertWithScaleAndRotation()
    {
        var doc = ParseSample();
        var insert = doc.Entities.Single(e => e.Type == "INSERT");
        Assert.True(insert.Segs.Count >= 3, "INSERT: geometria bloku (odcinek + okrąg)");
        var first = insert.Segs[0];
        double length = (first.P2 - first.P1).Length;
        Assert.Equal(20, length, 6);
    }

    [Fact]
    public void LwPolylineWithBulgeHasArcSegments()
    {
        var doc = ParseSample();
        var lwp = doc.Entities.Single(e => e.Type == "LWPOLYLINE");
        Assert.True(lwp.Segs.Count >= 4, $"LWPOLYLINE z bulge powinna mieć ≥4 odcinki, ma {lwp.Segs.Count}");
    }

    [Fact]
    public void BulgeSemicircle()
    {
        var segs = new List<Seg>();
        ParserInternals.BulgeSegs(segs, new Vec2(0, 0), new Vec2(1, 0), 1);
        Assert.True(segs.Count >= 8);
        double minY = segs.Min(s => Math.Min(s.P1.Y, s.P2.Y));
        double maxY = segs.Max(s => Math.Max(s.P1.Y, s.P2.Y));
        Assert.True(Math.Abs(Math.Abs(minY) - 0.5) < 1e-9 || Math.Abs(Math.Abs(maxY) - 0.5) < 1e-9,
            $"półokrąg: minY={minY}, maxY={maxY}");
    }

    [Fact]
    public void MatCompose()
    {
        var m = Mat2.Translate(10, 20).Mul(Mat2.Rotate(Math.PI / 2)).Mul(Mat2.Scale(2, 2));
        var p = m.Apply(new Vec2(1, 0));
        Assert.Equal(10, p.X, 9);
        Assert.Equal(22, p.Y, 9);
    }
}
