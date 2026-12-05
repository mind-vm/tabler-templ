# Review: externes Konzept „Standardisierter HTMX-Flow mit Go + templ“

Geprüft gegen den Stand v0.31.0 (`htmx`, `examples/crud`, `blocks/shell`). Quelle: externer Report
`htmx-templ-konzept.md`, nicht im Repo.

## Ergebnis

Der Report beschreibt ein **App-Gerüst** für eine einzelne Anwendung. tabler-templ ist eine **Bibliothek** plus
Referenz-Beispiele. Vieles aus dem Report gibt es hier schon, oft sorgfältiger (History-Restore, No-JS-Fallback,
CSP-Nonces, Fehler-Toasts). Wirklich neu und sinnvoll sind nur zwei Dinge:

1. **Selektor-Check im gerenderten HTML** (doppelte IDs, `hx-target`/`hx-include`, die ins Leere zeigen).
2. **Hinweis zur Live-Suche:** Das Eingabefeld gehört außerhalb des Bereichs, der ausgetauscht wird.

Alles andere ist schon da, passt nicht zu einer Bibliothek oder hat Fehler (siehe unten).

## Übernehmen

### 1. `htmx.CheckSelectors` (Report §9.1)

Ein Test-Helfer neben `htmx.CheckRoutes`, gleiche Signatur-Idee (`TB`):

```go
// CheckSelectors fails t for duplicate ids and for #id selectors in hx-target, hx-include,
// hx-indicator, hx-disabled-elt and hx-swap-oob that match no element in html.
func CheckSelectors(t TB, html string)
```

- Prüft nur `#id`-Selektoren; `closest …`, `this`, `find …` werden übersprungen.
- Ziele, die erst zur Laufzeit existieren (Dialog-Slot, Toasts aus `htmx.Setup`), gelten als erlaubt, wenn sie im
  übergebenen HTML vorkommen. Deshalb gegen die **ganze Seite** prüfen, nicht gegen ein Fragment.
- Eingehängt in die Tests von `examples/crud` und `examples/reference` sowie in den Seiten-Sweep der Demo.
- goquery ist eine neue Test-Abhängigkeit. Alternative: `golang.org/x/net/html`, falls schon im Modulgraph.

Der Nutzen ist hoch, der Aufwand klein. `CheckRoutes` deckt URLs ab, IDs und Selektoren bisher nicht.

### 2. Live-Suche außerhalb des Swap-Bereichs (Report §6.4, Hinweis)

Heute ist die Suche in `contacttable` ein gesendetes Formular **innerhalb** des Roots. Das ist ohne Live-Suche
korrekt. Kommt eine Live-Suche dazu (`input changed delay:300ms, search`), verliert das Feld bei `outerHTML` den
Fokus. Dann muss es raus aus dem Root und per `hx-include` eingebunden werden. Das gehört als Satz in die
`htmx`-Doku, nicht in Code.

## Schon vorhanden (nichts zu tun)

| Report | Im Repo |
|---|---|
| Full-Page oder Fragment je nach `HX-Request`, `Vary` | `htmx.Respond`, `FullPage`, `Frame.Page`, `htmx.Vary` |
| `Trigger`/`Retarget`/`Reswap`/`PushURL`/`Redirect` | Optionen von `Respond`, dazu `ReplaceURL`, `OOB`, `Trigger` mit Detail |
| 422-Config | `htmx.Setup` (`responseHandling` identisch, plus Fallback `...`) |
| Kopplung über Events | `examples/crud/ui/events` |
| Komponente setzt ihre eigene Root-ID, `outerHTML` | `contacttable.RootID`, `contactform.FormID` |
| Toasts per OOB, Modal-Slot | `htmx.Toast`, `CloseDialog`, Dialog in `Setup` |
| CSRF per `hx-headers` am `<body>` | `layout.BodyAttributes`, getestet in `blocks/layout` |

## Nicht übernehmen

| Report | Warum nicht |
|---|---|
| `IsHX` schließt `HX-Boosted` aus (§4.5) | Bricht das Muster in `contacttable`: Geboostete Links und das Suchformular erwarten das Fragment. Den History-Restore (`HX-History-Restore-Request`) behandelt der Report dagegen gar nicht, `htmx.IsHTMX` schon. |
| Typen `hx.ID`/`Event`/`Swap` und Ressourcen-Schema `R("user")` (§4.1–4.2) | Kaum Gewinn gegenüber den Konstanten pro Komponente (`FormID`, `events.Saved`). Das feste Schema `<res>-table/-form/-row` passt nur auf CRUD-Listen und würde die Komponenten an einen Namen statt an ihr Paket binden. |
| Attribut-Builder und Presets (§4.3–4.4) | Versteckt das Markup hinter einer zweiten DSL. `hx-*` in `.templ` bleibt lesbar; URLs und IDs kommen schon aus Go (`Route`, `Target`). Die Presets zielen auf `hx-delete` und `hx-confirm` und haben damit keinen No-JS-Fallback. Das Repo nutzt `method="post"`, PRG und einen eigenen Bestätigungsdialog. |
| `Bind[T]` / `FormHandler[T]` (§5) | Bringt `go-playground/validator` und `gorilla/schema` in eine Bibliothek. Fehlerhaft: Fehler von `ParseForm` und `Decode` werden verschluckt. `err.Error()` landet ungefiltert beim Nutzer. Jeder Fehler aus `onValid` (auch 500 oder 409) wird zu 422. Wenn `onValid` schon geschrieben hat, kommt `WriteHeader(422)` zu spät. `htmx.Error` mit `Rule` löst das schon sauber. |
| `ParseList`, `Column[T]` → `TableVM` (§6) | App-Ebene. Wäre höchstens ein Kandidat für den Starter (`cmd/new`), wenn es dort mehrere Listen gibt. Die Zellen über `templ.Raw(templ.EscapeString(…))` zu bauen ist unnötig umständlich. |
| CI-`grep` gegen `id="…"` und `hx-*="…"` in `.templ` (§9.2) | Würde jede Tabler-Komponente der Bibliothek treffen. Der Selektor-Check (oben) und der vorhandene Test gegen URL-Literale prüfen das Gemeinte genauer. |
| Löschen per `outerHTML` auf die Zeile (§4.4) | Funktioniert mit der eigenen 422-Config nur bei 200 und leerem Body, nicht bei 204. Das Repo löst es über ein Event und das Neuladen der Liste, mit Undo-Toast. |
| `Trigger(Created, Changed)` und Toast „hört auf user-created“ (§5.3, §7) | Widerspricht §8 (Toast per OOB vom Helfer). Zwei Events für eine Änderung bringen nichts; `events.ListChanged` bündelt das. |

## Umgesetzt (Branch `htmx-check-selectors`)

1. `htmx.CheckSelectors` in `htmx/selectors.go` mit Tests. Die Prüfung läuft auf jeder Demo-Seite (`cmd/demo`
   `TestSelectors`, auch `/crud` und `/mcpapp`), auf der CRUD-Startseite und auf allen Seiten der Referenz.
2. Der Absatz zur Live-Suche steht in der Paket-Doku von `htmx`, `CheckSelectors` in der README.

Der Check hat beim ersten Lauf zwei echte Fehler gefunden, beide sind behoben:

- `sidebar.Group` ohne `Label` gab jeder Gruppe dieselbe id `kit-sidebar-group-` (CRUD-Seitenleiste hat zwei
  davon). Jetzt gibt es ohne Label und ohne `ID` keine id mehr.
- Die Konzept-Seite der Referenz gab `#gs-30` zweimal: Eine Zelle, die nur auf GS-30 verweist, bekam auch den
  Anker. Jetzt bekommt nur die erste Zelle einer Regel-Zeile den Anker.
