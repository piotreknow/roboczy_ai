// Polecenie Podgląd DXF: prosta, szybka przeglądarka plików DXF.
//
// Użycie:
//
//	PodgladDXF.exe plik.dxf [plik2.dxf ...]
//	PodgladDXF.exe /install      – dodaje „Podgląd DXF” do menu kontekstowego .dxf (HKCU, bez administratora)
//	PodgladDXF.exe /uninstall    – usuwa wpis z menu kontekstowego
//
// Tę samą instalację można wykonać przyciskiem w pasku na dole okna programu.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"dxfviewer/ctxmenu"
	"dxfviewer/ui"
	"dxfviewer/windrop"
)

func main() {
	args := os.Args[1:]
	for _, a := range args {
		switch strings.ToLower(a) {
		case "/install", "--install", "install":
			if err := ctxmenu.Install(); err != nil {
				messageBox("Podgląd DXF", "Nie udało się dodać wpisu do menu kontekstowego:\n"+err.Error(), true)
				os.Exit(1)
			}
			messageBox("Podgląd DXF", "Dodano „Podgląd DXF” do menu kontekstowego plików .dxf.\nKliknij plik .dxf prawym przyciskiem myszy, aby skorzystać.", false)
			return
		case "/uninstall", "--uninstall", "uninstall":
			if err := ctxmenu.Uninstall(); err != nil {
				messageBox("Podgląd DXF", "Nie udało się usunąć wpisu:\n"+err.Error(), true)
				os.Exit(1)
			}
			messageBox("Podgląd DXF", "Usunięto wpis „Podgląd DXF” z menu kontekstowego.", false)
			return
		case "/help", "--help", "-h", "help":
			fmt.Print(usage)
			return
		}
	}

	var files []string
	for _, a := range args {
		if strings.EqualFold(filepath.Ext(a), ".dxf") {
			files = append(files, a)
		}
	}

	ebiten.SetWindowSize(1280, 800)
	ebiten.SetWindowTitle("Podgląd DXF")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	dropCh := make(chan []string, 16)
	windrop.Hook("Podgląd DXF", dropCh)
	viewer := ui.New(files)
	viewer.SetDropChannel(dropCh)
	if err := ebiten.RunGame(viewer); err != nil {
		if !errors.Is(err, ebiten.Termination) {
			messageBox("Podgląd DXF – błąd", "Program zakończył się błędem:\n"+err.Error(), true)
		}
		os.Exit(1)
	}
}

const usage = `Podgląd DXF – szybka przeglądarka plików DXF

Użycie:
  PodgladDXF.exe plik.dxf [plik2.dxf ...]
  PodgladDXF.exe /install      dodaje „Podgląd DXF” do menu kontekstowego .dxf
  PodgladDXF.exe /uninstall    usuwa wpis z menu kontekstowego

Sterowanie w oknie:
  kółko myszy          zoom
  lewy/środkowy przycisk + przeciąganie   przesuwanie widoku
  F lub Home           dopasuj widok do rysunku
  Tab, PgUp, PgDn      przełączanie zakładek (wiele plików)
`
