namespace DxfLib;

public struct Vec2
{
    public double X, Y;

    public Vec2(double x, double y) { X = x; Y = y; }

    public static Vec2 operator +(Vec2 a, Vec2 b) => new(a.X + b.X, a.Y + b.Y);
    public static Vec2 operator -(Vec2 a, Vec2 b) => new(a.X - b.X, a.Y - b.Y);
    public readonly double Length => Math.Sqrt(X * X + Y * Y);
}

public readonly record struct Seg(Vec2 P1, Vec2 P2);

public readonly record struct Tri(Vec2 P1, Vec2 P2, Vec2 P3);

public sealed record Label(Vec2 Pos, string Text, double Height, double RotDeg);

public readonly record struct Col(byte R, byte G, byte B);

public struct BBox
{
    public Vec2 Min, Max;
    public bool Valid;

    public void Add(Vec2 p)
    {
        if (!Valid)
        {
            Min = Max = p;
            Valid = true;
            return;
        }
        if (p.X < Min.X) Min.X = p.X;
        if (p.Y < Min.Y) Min.Y = p.Y;
        if (p.X > Max.X) Max.X = p.X;
        if (p.Y > Max.Y) Max.Y = p.Y;
    }

    public readonly bool Intersects(in BBox o) =>
        Valid && o.Valid &&
        o.Min.X <= Max.X && o.Max.X >= Min.X &&
        o.Min.Y <= Max.Y && o.Max.Y >= Min.Y;
}

/// <summary>Macierz afiniczna 2D: x' = A*x + C*y + E, y' = B*x + D*y + F.</summary>
public readonly struct Mat2
{
    public readonly double A, B, C, D, E, F;

    public static readonly Mat2 Identity = new(1, 0, 0, 1, 0, 0);

    public Mat2(double a, double b, double c, double d, double e, double f)
    {
        A = a; B = b; C = c; D = d; E = e; F = f;
    }

    public static Mat2 Translate(double x, double y) => new(1, 0, 0, 1, x, y);

    public static Mat2 Scale(double sx, double sy) => new(sx, 0, 0, sy, 0, 0);

    public static Mat2 Rotate(double rad)
    {
        double ca = Math.Cos(rad), sa = Math.Sin(rad);
        return new Mat2(ca, sa, -sa, ca, 0, 0);
    }

    public Vec2 Apply(Vec2 p) => new(A * p.X + C * p.Y + E, B * p.X + D * p.Y + F);

    public double ScaleFactor()
    {
        double sx = Math.Sqrt(A * A + B * B);
        double sy = Math.Sqrt(C * C + D * D);
        double s = (sx + sy) / 2;
        return double.IsNaN(s) || double.IsInfinity(s) || s == 0 ? 1 : s;
    }

    /// <summary>Zwraca macierz, która najpierw aplikuje o, potem this:
    /// (m.Mul(o)).Apply(p) == m.Apply(o.Apply(p)).</summary>
    public Mat2 Mul(in Mat2 o) => new(
        A * o.A + C * o.B,
        B * o.A + D * o.B,
        A * o.C + C * o.D,
        B * o.C + D * o.D,
        A * o.E + C * o.F + E,
        B * o.E + D * o.F + F);
}
