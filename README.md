# Podgląd DXF

Szybka przeglądarka plików **DXF** dla Windows, napisana w **C# / .NET 8 (WinForms)** — jeden plik `.exe`, bez instalacji i bez wymaganego środowiska .NET (wersja self-contained).

## Funkcje

- Podgląd rysunków DXF (ASCII, R12–R2018): linie, polilinie (z łukami „bulge”), okręgi, łuki, elipsy, splajny, bloki (INSERT z rotacją/skalą/tablicami), teksty (TEXT/MTEXT), SOLID/3DFACE, LEADER.
- Kolory ACI (przybliżona paleta) oraz true color (kod 420), kolory warstw.
- **Przeciągnij pliki `.dxf` myszką na okno** — każdy plik to zakładka.
- Przycisk **„+ Pliki”** — systemowy eksplorator z zaznaczaniem wielu plików.
- Przycisk **„Zainstaluj w menu kontekstowym”** — dodaje pozycję **„Podgląd DXF”** dla plików `.dxf` w Eksploratorze Windows (rejestr HKCU, bez uprawnień administratora); po instalacji ten sam przycisk usuwa wpis.
- Zoom kółkiem myszy w miejscu kursora, przesuwanie przeciąganiem, dopasowanie widoku (F), zakładki (Tab / PgUp / PgDn).

## Użycie

1. Pobierz `dist/PodgladDXF.exe` i zapisz w dowolnym folderze.
2. Uruchom program i korzystaj: przeciągnij pliki na okno albo kliknij **„+ Pliki”**.
3. Kliknij **„Zainstaluj w menu kontekstowym”**, aby klik prawym przyciskiem na pliku `.dxf` otwierał podgląd (alternatywnie: `PodgladDXF.exe /install` z linii poleceń; `/uninstall` usuwa wpis).

## Struktura projektu

| Katalog | Zawartość |
|---|---|
| `DxfLib/` | Parser DXF (czysty .NET, bez GUI) |
| `DxfLib.Tests/` | Testy parsera (xunit, `dotnet test`) |
| `PodgladDXF/` | Aplikacja WinForms |
| `dist/` | Zbudowany `PodgladDXF.exe` (Windows x64, single-file) |

## Budowanie ze źródeł

Wymagany .NET SDK 8.0:

```
dotnet test DxfLib.Tests
dotnet publish PodgladDXF -c Release -r win-x64 --self-contained true ^
  -p:PublishSingleFile=true -p:EnableCompressionInSingleFile=true ^
  -p:IncludeNativeLibrariesForSelfExtract=true -o dist-publish
```

## Ograniczenia

- Pliki binarnego DXF (AutoCAD Binary DXF) nie są obsługiwane — zapisz rysunek jako ASCII DXF.
- Wymiary (DIMENSION), kreskowania (HATCH) i rzuty nie są rysowane.
- Paleta kolorów ACI 10–249 jest odtworzona wzorowo (może się nieznacznie różnić od AutoCAD-a).
