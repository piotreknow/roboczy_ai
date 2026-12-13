namespace DxfLib;

public sealed class DxfLayer
{
    public string Name = "";
    public int ColorIdx;
    public uint TrueCol;
    public bool HasTrue;
    public bool Off;
}

public sealed class DxfEntity
{
    public string Type = "";
    public string Layer = "";
    public Col Color = new(255, 255, 255);
    public List<Seg> Segs = new();
    public List<Tri> Tris = new();
    public List<Label> Labels = new();
    public BBox BBox;

    public int GeometryCount => Segs.Count + Tris.Count + Labels.Count;
}

/// <summary>Surowa encja: typ + lista par kod–wartość.</summary>
public sealed class DxfRawEntity
{
    public string Type = "";
    public IReadOnlyList<DxfPair> Ps = Array.Empty<DxfPair>();

    public double F(int code, double def)
    {
        foreach (var p in Ps)
            if (p.Code == code) return p.Num;
        return def;
    }

    public string S(int code, string def)
    {
        foreach (var p in Ps)
            if (p.Code == code) return p.Key;
        return def;
    }
}

public readonly record struct DxfPair(int Code, string Str)
{
    public string Key => Str.Trim();
    public double Num => double.TryParse(Str.Trim(), System.Globalization.CultureInfo.InvariantCulture, out var v) ? v : 0;
}

public sealed class DxfBlock
{
    public string Name = "";
    public Vec2 Base;
    public List<DxfRawEntity> RawEnts = new();
}

public sealed class DxfDoc
{
    public Dictionary<string, DxfLayer> Layers = new(StringComparer.OrdinalIgnoreCase);
    public Dictionary<string, DxfBlock> Blocks = new(StringComparer.OrdinalIgnoreCase);
    public List<DxfEntity> Entities = new();
    public BBox BBox;
}
