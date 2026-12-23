# entropyCube

Pole kostek Rubika w rzucie ortogonalnym. Każda kostka w kółko się miesza i układa.

Na starcie wybierasz liczbę kostek (od 1 do 1000) i seed. Seed decyduje o rozmieszczeniu kostek i o ruchach mieszania, więc ten sam seed z tą samą liczbą kostek daje zawsze to samo.

## Uruchomienie

Potrzebujesz Go 1.27.5 lub nowszego.

```
git clone https://github.com/cmosed/entropyCube.git
cd entropyCube
go build
```

Na Windows powstaje `entropyCube.exe` i nie trzeba do tego kompilatora C. Program był sprawdzany tylko na Windows. Na innych systemach zajrzyj najpierw do [wymagań Ebitengine](https://ebitengine.org/en/documents/install.html), biblioteki, która rysuje obraz.

| Parametr | Działanie |
| --- | --- |
| `-n 100` | liczba kostek; pomija ekran startowy |
| `-seed 777` | seed od 0 do 999999999; bez niego jest losowy |

## Sterowanie

Ekran startowy:

| Klawisz | Działanie |
| --- | --- |
| cyfry, Backspace | wpisywanie wartości |
| Tab | przejście między liczbą kostek a seedem |
| strzałki, kółko myszy | zmiana wartości o 1, z Shift o 10 |
| R | losowy seed |
| Enter | start |

W trakcie działania:

| Klawisz | Działanie |
| --- | --- |
| Spacja | pauza |
| R | nowy losowy seed |
| przeciąganie myszą | obrót widoku |
| kółko myszy | przybliżenie |
| V | powrót do domyślnego widoku |
| H | ukrycie napisów |
| Esc | ekran startowy |

F11 włącza i wyłącza pełny ekran.

## Jak to działa

- **Układ.** Kostki zajmują pola siatki od środka na zewnątrz. Szum zależny od seeda opóźnia zajęcie niektórych pól, stąd luki i nierówny brzeg, a drugi szum ustala wysokości.
- **Cykl.** Trwa 15 sekund: 20 losowych ruchów, chwila przerwy, te same ruchy cofnięte w odwrotnej kolejności i odpoczynek. Program nie szuka rozwiązania, tylko cofa mieszanie. Kostki dalej od środka zaczynają później, więc przez pole przechodzi fala.
- **Entropia.** Liczba na dole ekranu to entropia Shannona kolorów na ściance, w bitach, uśredniona po wszystkich ściankach i kostkach. Ułożone kostki mają 0.
- **Rysowanie.** Kostki są rysowane od najdalszej do najbliższej, bez bufora głębi. Kostka w trakcie ruchu dzieli się na dwa bloki: obracaną warstwę i resztę.

Testy uruchamia `go test ./...`.

## Licencja

Copyright (C) 2026 cmosed

Program jest wolnym oprogramowaniem na licencji GNU General Public License w wersji 3. Pełny tekst jest w pliku [LICENSE](LICENSE). Program jest rozpowszechniany bez żadnej gwarancji.
