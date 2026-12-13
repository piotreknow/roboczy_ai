using Microsoft.Win32;

namespace PodgladDXF;

/// <summary>Dodaje/usuwa pozycję „Podgląd DXF” w menu kontekstowym plików .dxf
/// w Eksploratorze Windows (rejestr użytkownika HKCU, bez uprawnień administratora).</summary>
internal static class CtxMenu
{
    private const string KeyPath = @"Software\Classes\SystemFileAssociations\.dxf\shell\PodgladDXF";

    public static void Install()
    {
        string exe = Application.ExecutablePath;
        using var key = Registry.CurrentUser.CreateSubKey(KeyPath);
        key.SetValue(null, "Podgląd DXF");
        key.SetValue("Icon", exe);
        using var command = key.CreateSubKey("command");
        command.SetValue(null, $"\"{exe}\" \"%1\"");
    }

    public static void Uninstall()
    {
        try
        {
            using var shell = Registry.CurrentUser.OpenSubKey(
                @"Software\Classes\SystemFileAssociations\.dxf\shell", writable: true);
            shell?.DeleteSubKeyTree("PodgladDXF");
        }
        catch (ArgumentException)
        {
            // podklucz nie istnieje – nic do zrobienia
        }
    }

    public static bool IsInstalled()
    {
        using var command = Registry.CurrentUser.OpenSubKey(KeyPath + @"\command");
        return command is { ValueCount: > 0 };
    }
}
