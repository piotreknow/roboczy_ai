namespace DxfLib;

/// <summary>Wewnętrzna geometria udostępniona testom.</summary>
public static class ParserInternals
{
    public static void BulgeSegs(List<Seg> outSegs, Vec2 p1, Vec2 p2, double b) =>
        DxfParser.BulgeSegsForTests(outSegs, p1, p2, b);
}
