namespace DxfLib;

public static class Aci
{
    /// <summary>Przybliżony kolor RGB dla indeksu AutoCAD Color Index (1–255).
    /// Paleta 10–249 odtworzona wzorowo (24 odcienie × 10 poziomów).</summary>
    public static Col ColorAci(int i)
    {
        switch (i)
        {
            case <= 0: return new Col(0, 0, 0);
            case 7: return new Col(255, 255, 255);
            case 8: return new Col(128, 128, 128);
            case 9: return new Col(192, 192, 192);
            case < 10:
                return i switch
                {
                    1 => new Col(255, 0, 0),
                    2 => new Col(255, 255, 0),
                    3 => new Col(0, 255, 0),
                    4 => new Col(0, 255, 255),
                    5 => new Col(0, 0, 255),
                    6 => new Col(255, 0, 255),
                    _ => new Col(255, 255, 255),
                };
            case >= 250:
                byte g = (byte)(40 + (i - 250) * 40);
                return new Col(g, g, g);
        }

        int k = i - 10;
        double hue = k / 10 * 15.0;
        int j = k % 10;
        double sat, val;
        if (j < 5)
        {
            sat = 1;
            val = 1 - 0.2 * j;
        }
        else
        {
            sat = 0.5;
            val = 1 - 0.2 * (j - 5);
        }
        return Hsv(hue, sat, val);
    }

    private static Col Hsv(double h, double s, double v)
    {
        double c = v * s;
        double x = c * (1 - Math.Abs(h / 60 % 2 - 1));
        double m = v - c;
        (double r, double g, double b) = h switch
        {
            < 60 => (c, x, 0.0),
            < 120 => (x, c, 0.0),
            < 180 => (0.0, c, x),
            < 240 => (0.0, x, c),
            < 300 => (x, 0.0, c),
            _ => (c, 0.0, x),
        };
        return new Col(Clamp01(r + m), Clamp01(g + m), Clamp01(b + m));
    }

    private static byte Clamp01(double v) => (byte)(Math.Clamp(v, 0, 1) * 255);

    /// <summary>Zamienia wartość kodu 420 (0x00RRGGBB) na kolor.</summary>
    public static Col TrueColor(uint v) =>
        new((byte)(v >> 16), (byte)(v >> 8), (byte)v);
}
