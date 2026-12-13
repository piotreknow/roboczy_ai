namespace PodgladDXF;

internal static class Program
{
    [STAThread]
    private static void Main(string[] args)
    {
        foreach (var a in args)
        {
            var lower = a.ToLowerInvariant();
            if (lower is "/install" or "--install" or "install")
            {
                RunInstall(remove: false);
                return;
            }
            if (lower is "/uninstall" or "--uninstall" or "uninstall")
            {
                RunInstall(remove: true);
                return;
            }
            if (lower is "/help" or "--help" or "-h" or "help")
            {
                Console.Write(Usage);
                return;
            }
        }

        var files = args.Where(a => string.Equals(Path.GetExtension(a), ".dxf", StringComparison.OrdinalIgnoreCase)).ToList();

        ApplicationConfiguration.Initialize();
        Application.Run(new MainForm(files));
    }

    private static void RunInstall(bool remove)
    {
        try
        {
            if (remove)
            {
                CtxMenu.Uninstall();
                MessageBox.Show("Usunięto wpis „Podgląd DXF” z menu kontekstowego.", "Podgląd DXF",
                    MessageBoxButtons.OK, MessageBoxIcon.Information);
            }
            else
            {
                CtxMenu.Install();
                MessageBox.Show("Dodano „Podgląd DXF” do menu kontekstowego plików .dxf.\nKliknij plik .dxf prawym przyciskiem myszy, aby skorzystać.",
                    "Podgląd DXF", MessageBoxButtons.OK, MessageBoxIcon.Information);
            }
        }
        catch (Exception ex)
        {
            MessageBox.Show("Operacja nie powiodła się:\n" + ex.Message, "Podgląd DXF",
                MessageBoxButtons.OK, MessageBoxIcon.Error);
            Environment.ExitCode = 1;
        }
    }

    private const string Usage = """"
        Podgląd DXF – szybka przeglądarka plików DXF

        Użycie:
          PodgladDXF.exe plik.dxf [plik2.dxf ...]
          PodgladDXF.exe /install      dodaje „Podgląd DXF” do menu kontekstowego .dxf
          PodgladDXF.exe /uninstall    usuwa wpis z menu kontekstowego

        Sterowanie w oknie:
          kółko myszy          zoom
          lewy/środkowy przycisk + przeciąganie   przesuwanie widoku
          F lub Home           dopasuj widok do rysunku
          Tab, PgUp, PgDn      przełączanie zakładek (wiele plików)
        """";
}
