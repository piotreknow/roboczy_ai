# Podgląd DXF

Szybka, lekka przeglądarka plików **DXF** dla Windows — jeden plik `.exe`, bez instalacji.

## Funkcje

- Podgląd rysunków DXF (ASCII, R12–R2018): linie, polilinie (z wypukłością/łukami), okręgi, łuki, elipsy, splajny, bloki (INSERT z rotacją/skalą/tablicami), teksty (TEXT/MTEXT), SOLID/3DFACE, LEADER.
- Kolory ACI (przybliżona paleta) oraz true color (kod 420), kolory warstw.
- Zoom kółkiem myszy, przesuwanie przeciąganiem, dopasowanie widoku (F).
- Wiele plików naraz w zakładkach (Tab / PgUp / PgDn).

## Użycie

1. Pobierz `dist/PodgladDXF.exe` i zapisz w dowolnym folderze.
2. Uruchom program — okno można od razu używać:
   - **przeciągnij pliki `.dxf` myszką na okno**, albo
   - kliknij przycisk **„+ Pliki”** w pasku u góry, aby wybrać pliki w eksploratorze (można zaznaczyć kilka naraz).
3. Aby klik plikiem `.dxf` prawym przyciskiem otwierał podgląd, kliknij przycisk **„Zainstaluj w menu kontekstowym”** w pasku na dole okna (albo uruchom raz `PodgladDXF.exe /install` z linii poleceń). Przycisk działa dwukierunkowo — po instalacji zmienia się w **„Usuń z menu kontekstowego”**.

   Wpis trafia do rejestru użytkownika (HKCU) — nie wymaga uprawnień administratora.

## Sterowanie

| Klawisz / mysz | Działanie |
|---|---|
| Kółko myszy | zoom (w miejscu kursora) |
| Lewy/środkowy przycisk + przeciąganie | przesuwanie widoku |
| F / Home | dopasuj widok do rysunku |
| `+` / `-` | zoom |
| Tab, PgUp, PgDn | przełączanie zakładek |

## Budowanie ze źródeł

Wymagany Go 1.21+:

```
go build -trimpath -ldflags "-s -w -H windowsgui" -o dist/PodgladDXF.exe .
```

## Ograniczenia

- Pliki binarnego DXF (AutoCAD Binary DXF) nie są obsługiwane — zapisz rysunek jako ASCII DXF.
- Wymiary (DIMENSION), kreskowania (HATCH) i rzuty nie są rysowane.
- Paleta kolorów ACI 10–249 jest odtworzona wzorowo (może się nieznacznie różnić od AutoCAD-a).
