// Polecenie Podgląd DXF: prosta, szybka przeglądarka plików DXF.
//
// Użycie:
//
//	PodgladDXF.exe plik.dxf [plik2.dxf ...]
//	PodgladDXF.exe /install      – dodaje „Podgląd DXF” do menu kontekstowego .dxf (HKCU, bez administratora)
//	PodgladDXF.exe /uninstall    – usuwa wpis z menu kontekstowego
//	PodgladDXF.exe -no-drop      – wyłącza przeciąganie plików na okno (diagnostyka)
//
// Tę samą instalację można wykonać przyciskiem w pasku na dole okna programu.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"dxfviewer/ctxmenu"
	"dxfviewer/ui"
	"dxfviewer/windrop"
)

var logFile *os.File

func panicStack() string {
	return string(debug.Stack())
}

func logf(format string, args ...interface{}) {
	if logFile == nil {
		return
	}
	fmt.Fprintf(logFile, time.Now().Format("2006-01-02 15:04:05.000 ")+format+"\n", args...)
}

func openLog() {
	p := filepath.Join(os.TempDir(), "PodgladDXF.log")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return
	}
	logFile = f
	os.Stderr = f
}

func main() {
	openLog()
	logf("start, args=%v", os.Args)
	defer func() {
		if r := recover(); r != nil {
			logf("PANIKA: %v\n%s", r, panicStack())
			messageBox("Podgląd DXF – błąd krytyczny", fmt.Sprintf("Program przerwał działanie:\n%v\n\nSzczegóły: %%TEMP%%\\PodgladDXF.log", r), true)
			os.Exit(1)
		}
	}()

	args := os.Args[1:]
	noDrop := false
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
		case "-no-drop", "/no-drop":
			noDrop = true
		}
	}

	var files []string
	for _, a := range args {
		if strings.EqualFold(filepath.Ext(a), ".dxf") {
			files = append(files, a)
		}
	}
	logf("pliki z argumentów: %v", files)

	ebiten.SetWindowSize(1280, 800)
	ebiten.SetWindowTitle("Podgląd DXF")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	dropCh := make(chan []string, 16)
	if !noDrop {
		windrop.OnLog = func(s string) { logf("%s", s) }
		windrop.Hook("Podgląd DXF", dropCh)
	} else {
		logf("drag&drop wyłączony flagą -no-drop")
	}

	viewer := ui.New(files)
	viewer.SetDropChannel(dropCh)
	logf("uruchamiam RunGame")
	err := ebiten.RunGame(viewer)
	logf("RunGame zwrócił: %v", err)
	if err != nil {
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
  PodgladDXF.exe -no-drop      wyłącza przeciąganie plików na okno

Sterowanie w oknie:
  kółko myszy          zoom
  lewy/środkowy przycisk + przeciąganie   przesuwanie widoku
  F lub Home           dopasuj widok do rysunku
  Tab, PgUp, PgDn      przełączanie zakładek (wiele plików)
`
