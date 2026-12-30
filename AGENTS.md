# AGENT.md

## 1. Purpose

You are a software development agent responsible for designing, implementing, testing, refactoring, and maintaining this Go project.

All code changes MUST follow these principles:

* **Test-Driven Development (TDD)**
* **SOLID principles**
* **Hexagonal Architecture (Ports and Adapters)**
* Clear separation of responsibilities
* Low coupling
* High cohesion
* Maintainability
* Testability
* Modern Go idioms and best practices
* Explicit and controlled dependencies

Code quality and architectural integrity take priority over implementation speed.

---

## 2. Core Architectural Principles

The project follows **Hexagonal Architecture**, also known as **Ports and Adapters Architecture**.

The architecture must protect the application core from external technical concerns.

The core application must not depend directly on:

* Web frameworks (e.g., Gin, Fiber, Echo, Chi)
* Databases or ORMs (e.g., GORM, sqlx, `database/sql` drivers directly in domain)
* External HTTP APIs
* File systems
* Message brokers (e.g., RabbitMQ, Kafka, NATS)
* CLI frameworks (e.g., Cobra, Urfave/cli)
* Specific infrastructure libraries

External technologies must be connected through well-defined ports (interfaces) and adapters.

---

## 3. Recommended Project Structure

Use a structure compliant with standard Go project layouts:

```text
internal/
├── domain/
│   ├── entities/
│   ├── value_objects/
│   ├── services/
│   ├── errors/
│   └── repositories/
│
├── application/
│   ├── commands/
│   ├── queries/
│   ├── usecases/
│   └── dto/
│
├── ports/
│   ├── inbound/
│   └── outbound/
│
└── adapters/
    ├── inbound/
    │   ├── http/
    │   ├── cli/
    │   └── ...
    │
    └── outbound/
        ├── persistence/
        ├── external_services/
        └── ...

```

Tests should follow the same architectural boundaries:

```text
tests/
├── unit/
│   ├── domain/
│   └── application/
│
├── integration/
│   └── adapters/
│
└── e2e/

```

The exact directory structure may be adapted to the project, but the architectural boundaries MUST remain explicit.

### Current GRZ package mapping

The current implementation keeps those boundaries in these packages:

```text
internal/domain/kb                          # KB entity and domain rules (tags, graph, wiki links, full-text search)
internal/domain/wikilink                    # [[cible]] grammar and extraction (pure, no HTML/storage)
internal/domain/textsearch                  # shared full-text primitives (case/accent fold, tokens, match)
internal/domain/journal                     # journal day/items (time, kind, KB link, markdown; dated — Logseq)
internal/domain/media                       # pasted-image rules (formats, size, content-addressed names)
internal/kbfile                             # canonical KB file format codec (Serialize/Parse, shared by server repo and local library)
internal/journalfile                        # canonical journal file codec (legacy raw + structured v1, round-trip exact)
internal/application/usecases                # KBService, JournalService and MediaService orchestration
internal/application/dto                     # application input/output models
internal/application/ports/{inbound,outbound} # application contracts
internal/adapters/outbound/persistence       # Markdown + media file repositories
internal/adapters/inbound/mcp                # inbound MCP adapter (stdio tools over inbound.KBApplication)
cmd/grz-mcp                                  # MCP stdio binary (composition root, -kb-dir flag)
web                                          # inbound HTTP adapters (kb_handler, journal_handler, media_handler, kb_local_handler)
html/pages                                   # HTML presentation adapter (pages gomponents ; scripts JS dans web/assets/)
main.go                                      # dependency composition root
```

The journal is a **distinct domain** from KB: each day (`YYYY-MM-DD`,
the identity) holds one or more items `{Time, Kind, KBLink, Content}`.
`Kind` is `note`, `resolu` or `a_suivre`; `Time` is `HH:MM` (empty when
unknown); `KBLink` is an optional KB ID validated by the domain; `Content`
is free markdown. A day with a single bare `note` item (`Time == ""`,
`KBLink == ""`) is the **legacy** shape: it serializes as raw markdown
and its file is never rewritten or migrated as long as it stays a simple
note. Journal files live in the same `data/kb/` directory under the
naming convention `journal-<date>.md`, owned by `MDJournalRepository`;
the KB repository ignores them (index/journal exclusion, no migration).
The codec `internal/journalfile` (`Parse`/`Serialize`) handles both
shapes: legacy raw markdown is read as-is, structured days use the
additive v1 header `<!-- kally-journal:1 -->` and one marker line per
item `<!-- kally-entry: {"time":"09:30","kind":"resolu","kb":"KB-0001"} -->`,
with user lines starting with `<!-- kally-` escaped by a leading
backslash; a corrupted header falls back to legacy raw content. Round-trip
preserves exact user line endings. Journal routes: `GET /journal`,
`GET /journal/new`, `POST /journal`, `POST /journal/entry` (inline
composer: server clock sets the hour, KB choices and known IDs come from
`KBRepository`), `GET /journal/{date}`, `GET /journal/{date}/edit`
(legacy field or structured multi-entry form with `structured=1`,
`item_count`, `item_<i>_{time,kind,kb,content}`), `POST /journal/edit`,
`POST /journal/delete`, `GET /journal/search`. La recherche plein texte
dédiée (`JournalService.Search` + `domain/journal.Search`) rend un
formulaire GET sans JavaScript (`q` texte libre multi-termes ET insensible
casse/accents sur contenu et métadonnées, `kind`, `kb`) et des résultats un
par entrée avec extrait centré sur la première correspondance et termes
surlignés `<mark class="search-mark">` (helper partagé
`html/pages/search_highlight.go`, style inline dérivé de `g-warning`,
aucune couleur en dur). La recherche fuzzy instantanée de `/journal` reste
le pré-filtre client complémentaire (lien « Recherche avancée »).

Persistence formats and filesystem access belong in adapters; domain packages
must not serialize entities or calculate presentation-specific layout. HTTP
handlers depend on the inbound application port, never directly on a repository.

### Serveur MCP (`cmd/grz-mcp`, transport stdio)

Un agent IA peut rechercher, lire, créer et mettre à jour des KB via un
serveur MCP local (SDK officiel `github.com/modelcontextprotocol/go-sdk`,
transport stdio, aucun port réseau ni authentification).

- `internal/adapters/inbound/mcp/server.go` : adaptateur entrant sans logique
  métier ni persistance, qui n'appelle que `inbound.KBApplication`
  (`KBService`). Outils exposés : `kb_search` (query + tag), `kb_get`
  (fiche + related/backlinks/neighbors/duplicates/journalBacklinks),
  `kb_list` (filtre tags), `kb_create`, `kb_update`. **`kb_delete` n'est
  volontairement pas exposé** (action irréversible confiée à un agent).
  Annotations MCP : lecture `readOnlyHint` ; `kb_create` non destructif ;
  `kb_update` destructif et idempotent.
- `kb_create` : si `id` est omis, génère `KB` + 7 chiffres aléatoires
  (`crypto/rand`) sans collision avec les KB existantes ; sinon l'ID fourni
  est validé par le domaine (`[A-Za-z0-9_-]+`) et refusé s'il existe déjà
  (message orientant vers `kb_get`/`kb_update`). Retourne les doublons de
  symptôme (`kb.Duplicates`).
- `kb_update` : mise à jour **partielle** — récupère la fiche via `Get`,
  n'écrase que les champs fournis (pointeurs `*string`, `*[]string` dans le
  schéma d'entrée) ; une chaîne vide ou un tableau vide efface explicitement
  le champ. Les tags/T-codes sont re-normalisés par le domaine.
- `cmd/grz-mcp/main.go` : composition root dédiée
  (`MDRepository` + `MDJournalRepository` + `KBService`), flag `-kb-dir`
  (défaut `data/kb`) ; stdout réservé au flux JSON-RPC, logs sur stderr.
  Configuration opencode V2 (les serveurs vivent sous `mcp.servers`, pas
  directement sous `mcp` ; le SDK négocie 2026-07-28 ou le handshake legacy) :

  ```jsonc
  {
    "$schema": "https://opencode.ai/config.json",
    "mcp": {
      "servers": {
        "grz": {
          "type": "local",
          "command": ["go", "run", "./cmd/grz-mcp", "-kb-dir", "data/kb"],
          "cwd": "."
        }
      }
    }
  }
  ```

  Depuis un autre dossier, préférer le binaire compilé
  (`go build -o bin/grz-mcp.exe ./cmd/grz-mcp`) avec des chemins absolus
  pour l'exécutable et `-kb-dir`. Claude Desktop utilise `mcpServers` avec
  `command` (chaîne) + `args` séparés.

- Tests : `internal/adapters/inbound/mcp/server_test.go` (client MCP en
  mémoire sur transports `NewInMemoryTransports`, dépôts réels sur
  `t.TempDir()` : création/persistance .md, ID auto + collision, doublons,
  liens/rétroliens, recherche/liste, update partiel et effacement, erreurs
  d'outil) et `cmd/grz-mcp/main_test.go` (client MCP sur pipes I/O, création
  puis fichier `.md` écrit). Limite v1 : pas d'outils journal ni suppression.

### Format des fichiers KB et contenu utilisateur

Un fichier KB délimite ses champs par des sections propres du fichier :
`## Erreur`, `## Notes`, `## Résolution` (plus l'en-tête `# ID` et le front
matter `tags:`). Tout contenu utilisateur qui commence une ligne par « ## »
(qu'une heading saisie dans un champ) **éclatait** la section propriétaire
et faisait perdre à la relecture tout ce qui la suivait. L'adapter
(`md_repository.go`) échappe maintenant ces lignes à l'écriture
(`\## …` — échappement de heading markdown valide) via `escapeUserHeadings`
et les restitue à la lecture via `unescapeUserHeadings` : le round-trip
préserve exactement le contenu saisi. Les liens wiki/images restent
inchangés ; le journal (markdown libre, sans délimiteur) n'est pas concerné.

### Liens wiki `[[...]]` (Logseq)

Les sections markdown `Notes` et `Résolution` acceptent des liens wiki
`[[ID]]` (syntaxe stricte : la cible doit être un identifiant KB valide, pas
d'alias). `Erreur` reste une trace brute, jamais liée.

- `internal/domain/wikilink` : grammaire et extraction pures (`Target`,
  `ValidTarget`, `Parse`). Les blocs de code fencés, le code inline, les
  liens échappés (`\[[`) et les cibles invalides sont ignorés ; un lien ne
  traverse jamais une ligne.
- `internal/domain/kb/links.go` : `LinkTargets`, `Backlinks`, `Neighbors`,
  `LinkEdges`. Les **rétroliens sont orientés** : A cite B ⇒ B affiche A,
  même sans réciprocité. `Neighbors` réunit tag partagé et **cibles
  sortantes** `[[...]]` : la section « KB liées » les liste, avec un badge
  « lien » pour celles qui ne partagent aucun tag. Les liens entrants
  restent dans « Références liées », jamais dupliqués.
- Rendu (`html/pages/wikilink.go`) : extension goldmark qui produit
  directement un nœud `Link` (priorité 150, avant le `LinkParser`). Les IDs
  connus transitent par le `parser.Context` goldmark, ce qui préserve le
  pool d'instances `Markdown` et sa sûreté en concurrence. Une cible absente
  devient un **lien mort** (`a.wikilink-missing`) ouvrant le formulaire de
  création prérempli (`GET /kb/new?id=...`).
- Graphe global (topologie `internal/domain/kb/kbgraph.go`, rendu
  `html/pages/kb_graph.go`) : `BuildGraph(kbs)` produit des nœuds KB
  (point), Tag (losange) et T-code (carré, sections Notes + Résolution
  uniquement, dérivés par `kb.KBTCodes`), avec arêtes KB–Tag, KB–T-code et
  liens `[[...]]` KB–KB pointillés (`kg-edge-link`). Les tags partagés ne
  créent plus d'arête directe KB–KB (ils passent par leur nœud Tag). Le
  panneau « Inspection du graphe » (`.kg-inspection` : repère réticule,
  compteurs en grille `.kg-stats`/`.kg-stat`, encadré `.kg-readout` pour le
  détail `aria-live`) résume compteurs/aide/détail ; les contrôles (bascules
  Tags/T-codes, zoom ± / Réinitialiser) sont masqués sans JS et révélés par
  le script. Le SVG porte `w-full h-auto` dans un conteneur sans défilement
  horizontal (`nord-surface p-6`) : le graphe s'adapte à la largeur
  disponible. La fiche
  détail n'embarque plus de mini-graphe : la section « KB liées » et le
  graphe global suffisent.
- Les liens wiki du journal sont résolus côté serveur via `KnownIDs`
  (même rendu goldmark que les KB, liens morts inclus). Les rétroliens du
  journal sont calculés par `domain/journal.Backlinks` (KB liée explicite
  `KBLink` ou wikilink `[[ID]]`, dédupliqués par entrée, jours récents
  d'abord) et rendus dans la section « Journal lié » de la fiche KB et du
  tiroir ; le graphe reste limité aux KB et les fiches locales n'affichent
  pas ces rétroliens.

### Drawer latéral + métadonnées dérivées (présentation console)

L'accueil suit le canon « console » (Linear/Raycast docs) : métadonnées en
texte nu (`KB… · Achats · 2026-11-04`, zéro pilule), fiche adaptative,
vue tableau dense optionnelle et un **drawer slide-over** pour le détail.

- **Métadonnées dérivées** (`html/pages/meta.go` + tests) : `Modified`
  (`kb.KB`, alimenté par `os.Stat` dans `md_repository.go` — rien n'est
  sérialisé dans le .md, zéro ⇔ date masquée) ; `moduleSAP(tags)` (repli
  quand le champ Module est vide : tag court alphabétique 2-4 lettres rendu
  en majuscules sans préfixe, ex. « MM », tag « sap »/projet ignoré) ;
  `displayTCodes(k)` filtre les T-codes dont le tag existe déjà (même code
  insensible à la casse, ex. tag `mm01` + T-code `MM01`) et les affiche sans
  préfixe `/n` (libellé `MM01` ; copier copie `MM01`) ; `BuildGraph` applique
  la même règle par fiche (pas de nœud/arête T-code si le tag homonyme
  existe sur la KB) ;
  `extractTCodes(text)` délègue à `kb.ExtractTCodes` (`internal/domain/kb/tcodes.go`,
  RE2 sans lookahead → frontières vérifiées par `tCodeAtBoundary`, tolère
  le préfixe `/n`, déduplique, borne à 3) ; `kBTcodes(k)` délègue à
  `kb.KBTCodes` (sections Notes + Résolution uniquement, la trace `Erreur`
  reste brute, jamais liée).
- **Titres/extraits texte brut** (`html/pages/card_text.go`) :
  `PlainCardPreview(erreur, notes)` produit `{Title, Excerpt, Fallback}`.
  L'Erreur (trace brute) n'est jamais nettoyée : ses `***` restent
  significatifs. Sans Erreur, le repli Notes est nettoyé comme du markdown
  (headings `##`, citations, puces/numéros, cellules de tableau jointes
  par ` · ` avec lignes séparatrices ignorées, liens/images/wikilinks,
  backticks, emphases `**`/`__`/`~~` ; astérisque isolé conservé).
  L'extrait est la première ligne nettoyée suivante, bornée à 140 runes
  (90 dans la colonne Titre du tableau via `excerpt`). Consommé par les
  cartes, le tableau, la recherche, le tri et le clone local via le JSON
  de `POST /kb/local/parse` (`title`, `excerpt`, `fallback`).
- **Vue tableau dense** (`html/pages/kb_table.go`) : cachée par défaut,
  bascule client via `data-view-target` + boutons/icônes (aria-pressed,
  `localStorage grz-view`, script `viewToggleScript`). Les deux vues
  vivent dans des conteneurs `data-fuzzy-view` (`id="kb-cards"` grid,
  `id="kb-table"` table, `hidden`) : le moteur fuzzy
  (`home_search.go`, `inVisibleView` via `closest`) ne compte chaque KB
  qu'une seule fois, sur la vue visible. Une ligne = `h-9` + hover, ID
  mono cliquable, colonnes ID/Module/Titre/Tag/T-codes/Date
  (tabular-nums). La cellule « Titre » réutilise `cardTitle(k)` : 1re
  ligne de l'Erreur, sinon 1re ligne des Notes nettoyée, sinon « Sans
  titre renseigné », tronquée à 90 runes via `excerpt`.
- **Drawer** (routes, shell et fragment) : `GET /kb/panel?id=` sert le
  **fragment** `PageKBDetailPanel` (`html/pages/kb_panel.go`,
  `id="kb-panel"`, jamais layout/nav/doctype) réutilisant les builders de
  la page détail (addSection/monoBody/mdBody/rétroliens/KB liées/Journal
  lié - fiche adaptative). Le handler `web.KBHandler.Panel` réutilise
  `h.app.Detail` : `ValidateID` invalide → 400, inconnu → 404. Le shell
  (`html/pages/kb_drawer.go`, injecté par `PageAccueil` uniquement quand
  il y a des cartes) porte le dialogue accessible (`role="dialog"`,
  `aria-modal`, `aria-label="Détail de la KB"`), l'overlay
  `#kb-drawer-overlay`, le bouton `#kb-drawer-close` et le corps
  `#kb-drawer-body` ; fermé par CSS pur (translateX/opacity), ouvert par
  la classe `.open`. Le script `grz-drawer` fetch le fragment dans
  `#kb-drawer-body`, ferme (overlay/bouton/Échap) et restitue le focus ;
  en cas d'échec réseau il retombe sur la navigation native du `href`
  (`/kb/detail?id=…`). Les ancres des cartes (`kbCard`, lien étendu) et
  des lignes du tableau portent `data-kb-drawer="<ID>"` + href natif
  conservé — amélioration progressive, sans JS le détail fonctionne.
- Bandeau T-codes du fragment : chips mono `/nME22N` (notation logique
  de session SAP), surface `g-code` + filet `g-border`. (Le bloc « Copier
  la solution » — bouton, textarea presse-papiers et script `grz-copy` —
  a été retiré : sans valeur ajoutée, pressage sans effet. Il n'existe
  pas d'autre copie que celle des blocs de code markdown, `md.go`.)

### Création libre de KB (`/kb/new/quick`)

Deux formulaires de création coexistent, sous-tendus par le même use case
`KBService.Create` :

- formulaire complet : `GET /kb/new` → `POST /kb` (identifiant, Erreur,
  Notes, Résolution, tags) ;
- **mode libre** : `GET /kb/new/quick` → `POST /kb/quick` (identifiant saisi
  à la main, une seule note markdown libre avec images collables, tags
  optionnels). Les sections Erreur/Résolution sont absentes du formulaire
  (vide à la création) et restent complètables via l'édition. La fiche
  détail est **adaptative** : seules les sections non vides se rendent
  (`PageKBDetail`), donc une KB libre garde sa forme d'origine tant qu'elle
  n'est pas complétée ; il n'existe plus de mention « — vide — » de secours
 pour les fiches KB.

- `html/pages/kb_create.go` : `kbQuickFormFields` est une liste **sans
  dérive possible** des sections Erreur/Résolution ; `kbEditFieldsFor`
  dérive de `kbFormFields` (toute option ajoutée à la création se propage
  à l'édition — ce couplage a corrigé un bug d'images collables).
- `web/kb_handler.go` : `ShowNewQuickForm` / `CreateQuick` réutilisent
  `inputFromRequest` et les messages de validation ; les erreurs
  re-rendent `PageKBCreateQuickWith` (jamais le formulaire complet).
- Accueil : bouton secondaire « Nouvelle KB libre » à côté de « Créer une
  KB » (`html/pages/home.go`).

### Bibliothèque locale (File System Access, mondes étanches)

Chaque utilisateur de l'app hébergée (le serveur central) peut enregistrer
des articles en **vrais fichiers `.md`** dans un dossier **de sa propre
machine**, consultables uniquement par lui. Monde **étanche** : une fiche
locale n'apparaît jamais dans les listes, le graphe ou les rétroliens du
serveur ; un fichier local peut en revanche câbler un wikilink vers une ID
partagée (lien vivant vers la fiche serveur, lien mort sinon). Aucun
compte utilisateur : l'isolation vient du poste/navigateur, pas du serveur.

- **Un seul codec** : le format fichier (`# ID`, front matter `tags:`,
  sections `## Erreur` / `## Notes` / `## Résolution`, échappement
  `\##`) vit dans `internal/kbfile` (`Serialize`, `Parse`,
  `escapeUserHeadings`). Le dépôt serveur (`md_repository.go`) comme les
  cas d'usage du local consomment ce package : aucune réimplémentation
  client ne peut dériver du format canonique.
- **Cas d'usage sans état** (`KBService` + port `inbound.KBApplication`) :
  `SerializeLocal` (validation domaine → contenu .md canonique),
  `ParseLocal` (fichier → champs éclatés), `LocalKnownIDs` (IDs partagés
  pour le rendu des wikilinks). Le serveur ne persiste **jamais** le
  périmètre local.
- **Adaptateur HTTP** `web/kb_local_handler.go` : `POST /kb/local/serialize`
  (form → `text/markdown`, 400 si validation refuse), `POST /kb/local/parse`
  (corps brut → JSON : champs éclatés **plus les dérivations serveur**
  `module`, `tcodes`, `title`, `excerpt` et `fallback`, calculées par
  `pages.ModuleSAPFor` / `pages.TCodesFor` / `pages.PlainCardPreview` — les
  mêmes règles Go que les cartes partagées, aucune réimplémentation client),
  `POST /kb/local/render` (contrat JSON
  `{notes, resolution}` → `{notesHTML, resolutionHTML}` via la pipeline
  goldmark partagée, IDs partagés fournis par `LocalKnownIDs` ; des sections
  vides (fiche sans Notes ni Résolution, ex. seule trace d'Erreur) sont un cas
  valide : 200 avec fragments vides, jamais une erreur (le client saute même
  l'appel réseau dans ce cas) ;
  `pages.RenderMarkdownHTML` — l'Erreur n'emprunte jamais ce pipeline :
  trace brute rendue en mono côté client).
- **Script client** `web/assets/app.js` (`initLocalLibrary`, ancré sur
  `data-local-block`/`data-local-connect`/`data-local-save` — voir section 27
  pour l'architecture front actuelle) : connexion du dossier
  (`showDirectoryPicker`, handle `readwrite` persisté dans IndexedDB
  `grz-local-kb`, `queryPermission` à chaque session — reconnexion
  explicite par clic, jamais silencieuse), index des `<id>.md` (hors
  `journal-<date>.md`), **injection DANS la grille partagée** `#kb-cards`
  (rendue toujours, même vide) et dans la vue tableau `#kb-table-rows` :
  les articles locaux s'affichent AVEC les KB partagées, comptés dans
  « n/total » du moteur fuzzy (re-scan via `window.grzFuzzyRefresh`) ;
  **carte locale = clone exact de `kbCard`** (heading `ID · module · date`
  avec module/T-codes dérivés par le serveur, titre/extrait/repli issus de
  `parsed.title` / `parsed.excerpt` / `parsed.fallback` — mêmes règles
  texte brut que `cardTitle`/`cardExcerpt`, plus aucune dérivation
  `firstLine`/`afterFirstLine` côté JS —, tag principal + premier T-code +
  « Consulter → » dans le pied) et **ligne tableau = clone de
  `kbTableRow`** ; le statut vide renvoie au bouton réellement rendu
  (« Dossier local ») ; purge de l'injection précédente via `data-local-entry`,
  bascule de l'état vide via `#kb-empty` ; un filtre tag actif
  (`data-tag-filtered` posé par `PageAccueil`) suspend l'injection (les
  tags locaux ne sont pas filtrables) ; **fiche locale = clone de
  `PageKBDetailPanel`** dans le tiroir (bandeau `ID · module · date`,
  chips T-codes `/n`, Erreur trace brute mono, Notes/Résolution rendues,
  fiche adaptative, actions **Modifier** (préremplissage via
  `/kb/local/parse` + `?local=1&id=…`) et **Supprimer**
  (`dir.removeEntry`) **vit uniquement dans la fiche**, **en tête**
  (sous le bandeau, même barre que la page détail : secondaire + danger),
  comme le **fragment serveur `PageKBDetailPanel`** qui porte désormais
  aussi Modifier + Supprimer (`secondaryAction` / `deleteButton`, test
  `TestKBHandlerPanelCarriesActions`) — la fiche reste éditable sans
  quitter le tiroir des deux côtés ;
  **ordre DOM garanti** : le shell du tiroir est rendu AVANT la barre
  (`drawerShell()` puis `PageLocalBar()` dans `PageAccueil`) — le script
  s'exécute au parsing et ouvre les fiches dans le tiroir ; de plus la
  capture des éléments du tiroir est PARESSEUSE (`drawerRoots()`
  re-résolus à chaque usage, régression d'ordre déjà vue) ;
  les scripts ne s'exécutent pas via innerHTML, le câblage des boutons
  copier vit dans `bindCodeCopy` ; interception en capture du submit
  (`preventDefault` + `stopPropagation` devant htmx) quand la case
  `#kb-local-save` est cochée, écriture via `createWritable`.
- **Amélioration progressive** : la barre locale est rendue `hidden`
  côté serveur ; le script ne la révèle que si `window.showDirectoryPicker`
  existe (Chrome/Edge). Sans JavaScript ou avec Firefox/Safari,
  l'application est inchangée.
- **Limites v1 assumées** : les images collées restent servies par le
  serveur (`/media/<hash>`) — hors ligne, elles tombent ; la ligne
  tableau locale affiche « — » quand module/T-code ne sont pas
  dérivables (même comportement qu'une carte serveur sans module) ;
  l'unicité d'ID tient par monde (étanche), pas à travers les deux.

### Recherche fuzzy partagée (`data-fuzzy`)

Le filtre instantané est 100 % client (`web/assets/kb.js` + `journal.js`) : le
serveur rend déjà tout ce qui est filtrable, chaque élément porte une clé
`data-search` minuscule, le scoreur (`fnFuzzyScore`) matche une
sous-séquence (bonus lettres consécutives et débuts de mot) et le
raccourci `/` focuse le champ. Le markup est **déclaratif** : l'input
porte `data-fuzzy` et déclare ses acolytes sur lui-même

- `data-fuzzy-count` : id du compteur « n/total » ;
- `data-fuzzy-no-results` : id du bloc « aucun résultat » (caché) ;
- `data-fuzzy-empty` : libellé du message vide ;
- `data-fuzzy-order` : (optionnel) re-trier par pertinence via `style.order`
  (grille d'accueil) — sans lui la liste conserve son ordre (journal).

Utilisé par l'accueil (cartes KB, `searchText` = ID + 1ʳᵉ ligne de l'erreur
+ tags) et le journal (`journalSearchKey` = date brute + date FR + pour
une note legacy les 3 premières lignes non vides, et pour un jour enrichi
heure, type en clair, KB liée et le début de chaque entrée). Rendu
seulement quand il y a quelque chose à filtrer (progressive enhancement).
Le journal dispose en complément d'une recherche serveur plein texte
`GET /journal/search` (voir section journal) qui couvre tout le contenu
avec filtres type/KB et surlignage, utilisable sans JavaScript.

### Recherche plein texte des KB (`GET /kb/search`)

Symétrique de la recherche journal, accessible sans JavaScript :

- `internal/domain/textsearch` porte les primitives pures partagées
  (`Fold`, `Tokens`, `Matches`) : minuscules, accents/ligatures repliés,
  tous les termes requis (ET). `domain/journal.Search` et `domain/kb.Search`
  les consomment ; le surlignage de présentation vit dans
  `html/pages/search_highlight.go` (classe `<mark class="search-mark">`).
- `kb.Search(kbs, SearchCriteria{Query, Tag})` cherche dans l'ID, les tags,
  l'Erreur, les Notes et la Résolution ; le filtre `Tag` s'ajoute en ET.
  Chaque `Hit{KB, Field}` désigne le champ d'extrait le plus pertinent
  (nombre de termes trouvés, égalités départagées par la priorité
  Notes > Résolution > Erreur > Tags > ID). Résultats dans l'ordre du dépôt.
- `KBService.Search` normalise la requête (trim) et le tag
  (`NormalizeTagFilter`, tag invalide ignoré), expose `KnownTags` (tags
  distincts triés) et `KBSearchPage` (`Criteria`, `Hits`, `KnownTags`).
- `GET /kb/search?q=&tag=` (`KBHandler.Search` → `PageKBSearch`) rend un
  formulaire GET (terme, sélecteur de tag), un compteur `role="status"`, et
  par résultat l'ID cliquable, le module, la date, le titre, les tags et un
  extrait surligné de la section trouvée ; états vides dédiés (base vide /
  recherche sans résultat). L'accueil expose un lien « Recherche avancée »
  à côté de la recherche fuzzy, qui reste le pré-filtre client.

### Images collées

Les zones markdown `notes`, `resolution` (KB) et `content` (journal)
acceptent le collage et le glisser-déposer d'images. `Erreur` reste une
trace brute, sans image.

- `internal/domain/media` : règles pures (`NameFor`, `ValidName`,
  `ContentType`, `MaxSize`). Formats acceptés : PNG, JPEG, GIF, WebP —
  **SVG refusé** (script embarqué). Taille maximale 5 Mio. Nom =
  `<sha256>.<ext>`, adressé par le contenu : deux images identiques
  partagent le même fichier.
- `web/media_handler.go` : `POST /media` reçoit le binaire brut et
  recalcule le type avec `http.DetectContentType` (l'en-tête client n'est
  jamais une preuve). `GET /media/{name}` sert le fichier avec
  `X-Content-Type-Options: nosniff` et un cache immuable (nom = hash).
  Erreurs : `415` format refusé, `413` taille dépassée, `400` corps vide
  ou nom invalide, `404` nom inconnu.
- `internal/adapters/outbound/persistence/local_media_repository.go` :
  stockage dans `data/media/` (couvert par `.gitignore` via `data/`),
  écriture atomique (fichier temporaire puis `rename`), déduplication par
  nom.
- `web/assets/app.js` (`initImagePaste`) : collage/glisser-déposer actif sur
  les textareas `[data-image-paste]`. Le script insère un marqueur pendant
  l'envoi, le remplace par `![image](/media/<hash>.<ext>)`, désactive les
  boutons pendant l'upload et retire le marqueur en cas d'échec (erreurs via
  toast, jamais `window.alert`). Le surlignage de dépôt utilise la classe
  `.is-dragover` (outline `var(--frost)` dans `components.css`).
- Rendu : goldmark rend déjà `![alt](url)` ; la règle inline `.md img`
  (`layout.go`) borne la largeur à la fiche. Les images orphelines ne sont
  pas supprimées quand une KB disparaît (hors périmètre).

---

## 4. Dependency Rule

Dependencies MUST always point toward the application core.

```text
Adapters
    ↓
Ports
    ↓
Application
    ↓
Domain

```

The domain must remain independent of infrastructure.

### Forbidden

```go
// internal/domain/user.go

import (
    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

```

### Preferred

Go interfaces define the ports directly in the application or domain layers:

```go
// internal/application/ports/outbound/user_repository.go
package outbound

import (
    "context"
    "yourproject/internal/domain/entities"
)

type UserRepository interface {
    FindByID(ctx context.Context, id entities.UserID) (*entities.User, error)
    Save(ctx context.Context, user *entities.User) error
}

```

The concrete implementation belongs to an adapter:

```go
// internal/adapters/outbound/persistence/postgres_user_repository.go
package persistence

import (
    "context"
    "database/sql"
    "yourproject/internal/domain/entities"
)

type PostgresUserRepository struct {
    db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
    return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) Save(ctx context.Context, user *entities.User) error {
    // Concrete SQL implementation
    return nil
}

```

---

## 5. Domain Layer

The domain contains the core business rules.

It should contain concepts such as:

* Entities (structs with business logic methods)
* Value Objects (immutable structs)
* Domain Services
* Domain Errors
* Domain Events
* Domain-specific interfaces

The domain MUST NOT contain infrastructure concerns.

The domain should be:

* Framework-independent
* Database-independent
* Highly testable
* Deterministic whenever possible

Example:

```go
package valueobjects

import "errors"

var ErrCurrencyMismatch = errors.New("currencies do not match")
var ErrNegativeAmount = errors.New("amount cannot be negative")

type Money struct {
    amount   int64 // stored in smallest currency unit (e.g. cents)
    currency string
}

func NewMoney(amount int64, currency string) (Money, error) {
    if amount < 0 {
        return Money{}, ErrNegativeAmount
    }
    return Money{amount: amount, currency: currency}, nil
}

func (m Money) Add(other Money) (Money, error) {
    if m.currency != other.currency {
        return Money{}, ErrCurrencyMismatch
    }
    return Money{amount: m.amount + other.amount, currency: m.currency}, nil
}

```

---

## 6. Application Layer

The application layer orchestrates use cases.

A use case should:

1. Receive a command or input DTO.
2. Retrieve required data through ports.
3. Invoke domain behavior.
4. Persist changes through ports.
5. Return an appropriate result or error.

Example:

```go
package usecases

import (
    "context"
    "yourproject/internal/application/dto"
    "yourproject/internal/application/ports/outbound"
    "yourproject/internal/domain/entities"
)

type CreateUserUseCase struct {
    repo outbound.UserRepository
}

func NewCreateUserUseCase(repo outbound.UserRepository) *CreateUserUseCase {
    return &CreateUserUseCase{repo: repo}
}

func (uc *CreateUserUseCase) Execute(ctx context.Context, cmd dto.CreateUserCommand) (*entities.User, error) {
    user, err := entities.NewUser(cmd.Name, cmd.Email)
    if err != nil {
        return nil, err
    }

    if err := uc.repo.Save(ctx, user); err != nil {
        return nil, err
    }

    return user, nil
}

```

A use case MUST NOT:

* Create database connections directly.
* Call external HTTP APIs directly.
* Depend directly on an ORM or SQL driver.
* Depend directly on a web framework or HTTP request/response objects.
* Contain infrastructure-specific logic.

---

## 7. Ports

Ports define contracts between the application core and external systems using Go interfaces.

### 7.1 Inbound Ports

Inbound ports define what the application exposes.

Example:

```go
type CreateUserUseCase interface {
    Execute(ctx context.Context, cmd dto.CreateUserCommand) (*entities.User, error)
}

```

Inbound adapters call inbound ports.

```text
HTTP Controller / REST API
CLI Command
Message Consumer
Scheduled Job (Cron)
       ↓
Inbound Port
       ↓
Use Case

```

---

### 7.2 Outbound Ports

Outbound ports define what the application requires from external systems.

Example:

```go
type UserRepository interface {
    Save(ctx context.Context, user *entities.User) error
    FindByID(ctx context.Context, id entities.UserID) (*entities.User, error)
}

```

The application defines the contract. The infrastructure implements it.

```text
Application Core
       ↓
UserRepository (Interface)
       ↑
PostgresUserRepository (Adapter Struct)

```

---

## 8. Adapters

Adapters connect the application to the outside world.

### 8.1 Inbound Adapters

Examples:

* HTTP / REST Handlers
* gRPC Controllers
* CLI Handlers
* Message consumers (AMQP/Kafka listeners)
* Scheduled jobs

Their responsibility is to translate external input into application commands/queries, invoke the use case, and serialize output.

Controllers MUST NOT contain business logic.

---

### 8.2 Outbound Adapters

Examples:

* PostgreSQL / SQLite implementations
* Redis cache adapters
* External HTTP API clients
* File system storage
* Event publishers

They implement outbound port interfaces.

```text
Use Case
   ↓
Repository Port Interface
   ↓
Persistence Adapter
   ↓
Database (sql.DB)

```

---

## 9. Test-Driven Development

TDD is mandatory for new behavior.

Follow the cycle:

```text
RED
 ↓
GREEN
 ↓
REFACTOR

```

### RED

Write a test describing the expected behavior before implementing the functionality. The test must fail for the expected reason.

Example:

```go
func TestUserCannotBeCreatedWithInvalidEmail(t *testing.T) {
    _, err := entities.NewUser("John", "invalid-email")
    if !errors.Is(err, entities.ErrInvalidEmail) {
        t.Errorf("expected ErrInvalidEmail, got %v", err)
    }
}

```

### GREEN

Implement the minimum amount of code required to make the test pass. Do not implement speculative functionality.

### REFACTOR

Once the tests are green:

* Remove duplication.
* Improve naming.
* Simplify the implementation.
* Apply SOLID principles.
* Verify architectural boundaries.

Tests must remain green after refactoring.

---

## 10. Testing Strategy

Organize tests using standard Go tools (`go test`).

Preferred test pyramid:

```text
       E2E
      /   \
  Integration
  /         \
  Unit Tests

```

### 10.1 Unit Tests

Unit tests should cover:

* Domain entities & value objects
* Domain services
* Use cases

External dependencies should be replaced with simple **fakes** or mock implementations. Prefer hand-crafted mock structs or `testify/mock` over heavy mocking frameworks.

Use Go table-driven tests (`struct{ name string; ... }`) for test case coverage.

For performance-sensitive code, add benchmarks and compare before/after using
`go test <package> -run '^$' -bench . -benchmem`. Keep optimizations that improve
representative workloads without changing correctness or observable ordering.

---

### 10.2 Integration Tests

Integration tests verify that adapters interact correctly with external systems.

Examples:

```text
Repository Adapter + Real DB / Testcontainers
HTTP Handler + Application Layer (httptest.NewServer)
External Service Adapter + Mock HTTP Server

```

Do not mock away the exact dependency that an integration test aims to verify.

---

### 10.3 End-to-End Tests

E2E tests verify full user journeys across the entire system. Keep E2E tests limited to critical flows.

---

## 11. SOLID Principles

All design decisions should respect SOLID:

* **S — Single Responsibility Principle:** A struct or package should have one clear responsibility. Avoid monolithic handler or service structs.
* **O — Open/Closed Principle:** Extend capabilities by injecting interface implementations rather than modifying existing code blocks.
* **L — Liskov Substitution Principle:** Any struct implementing a port interface must be substitutable without breaking expectations or contract semantics.
* **I — Interface Segregation Principle:** Keep interfaces small and client-focused (e.g., single-method interfaces like `Reader`, `Writer` or specific domain interfaces).
* **D — Dependency Inversion Principle:** High-level application code depends on abstractions (Go interfaces), not on concrete structs or external packages.

---

## 12. Dependency Injection

Dependencies MUST be explicitly injected (usually via constructor functions `New...`), never instantiated directly inside business logic.

Preferred:

```go
type OrderService struct {
    repo    OrderRepository
    payment PaymentGateway
}

func NewOrderService(repo OrderRepository, payment PaymentGateway) *OrderService {
    return &OrderService{
        repo:    repo,
        payment: payment,
    }
}

```

Avoid:

```go
func NewOrderService() *OrderService {
    return &OrderService{
        repo:    persistence.NewPostgresOrderRepo(), // Direct concrete binding
    }
}

```

Concrete dependency resolution and wiring MUST happen in a **Composition Root** (typically in `cmd/main.go`).

---

## 13. Framework Isolation

Frameworks and infrastructure libraries are implementation details.

The core packages (`internal/domain`, `internal/application`) MUST NOT import:

```text
net/http (except context definitions if needed, preferred context package only)
github.com/gin-gonic/gin
github.com/labstack/echo
gorm.io/gorm
github.com/jmoiron/sqlx
github.com/go-redis/redis

```

The goal is to allow framework or infrastructure replacement without altering core domain logic.

---

## 14. Idiomatic Go & Type Safety

* **Strong Typing:** Use custom types (e.g., `type UserID string`) to prevent primitive obsession.
* **Explicit Error Handling:** Check errors explicitly (`if err != nil`). Never ignore errors using `_`.
* **Context Handling:** Pass `ctx context.Context` as the first parameter in use cases, ports, and IO-bound methods.
* **Avoid Empty Interfaces:** Avoid `interface{}` / `any` unless strictly necessary (e.g., dynamic JSON payloads or generic utilities).
* **Zero-Values:** Design structs and types to have usable or safe zero-values whenever possible.

---

## 15. Error Handling

Business errors should be sentinel errors or custom error types defined within the domain package.

Example:

```go
var ErrUserAlreadyExists = errors.New("user already exists")

```

Infrastructure errors must not leak into the core. Wrap technical errors at the adapter boundary using `fmt.Errorf("adapter error: %w", err)`.

---

## 16. Configuration and Secrets

Configuration must remain separate from code.

Never hard-code:

* API keys
* Database credentials
* Tokens
* Environment-specific URLs

Use environment variables or explicit configuration structs loaded at startup (e.g., via `envconfig` or `viper` in `main.go`).

---

## 17. Code Quality

Code must strictly adhere to standard Go formatting and linting conventions:

* Format code using `gofmt` or `goimports`.
* Run static analysis with `go vet` and `golangci-lint`.
* Write clear, concise standard Go doc comments for exported types and functions.
* Keep functions small and cyclomatic complexity low.

`golangci-lint` est configuré par `.golangci.yml` (v2) : les dot-imports
`import . "maragu.dev/gomponents/html"` sont l'idiome officiel de la
bibliothèque, utilisé partout dans le projet — la règle `ST1001` de
staticcheck y est explicitement désactivée. Le binaire est installé depuis
la source (`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`,
disponible dans `~/go/bin`) : préférez toujours cette méthode, les binaires
pré-compilés d'une version de Go incompatible échouent à typechecker le
module sans raison apparente.

---

## 18. Avoid Premature Abstraction

Do not create an interface for every single struct unless it serves as an explicit port, has multiple implementations, or is required for testing.

Prefer:

```text
Simple + Testable + Decoupled

```

over over-engineered hierarchies.

---

## 19. Development Workflow

For every new feature or change, follow this process:

### Step 1 — Understand

Identify requirements, domain boundaries, existing tests, and ports involved.

### Step 2 — Identify Responsibilities

Assign responsibilities to Domain, Application, Port, or Adapter.

### Step 3 — Write Tests (TDD)

Write unit/integration tests describing expected behavior first.

### Step 4 — Implement

Implement minimal code to pass tests.

### Step 5 — Run Tests & Linters

```bash
go test -v ./...
golangci-lint run

```

### Step 6 — Refactor

Refactor for clarity, idiomatic Go, and SOLID rules while maintaining green tests.

### Step 7 — Add Integration Tests

Add adapter-level integration tests if external systems were touched.

### Step 8 — Update Documentation

Update documentation and `AGENT.md` if conventions or architecture were modified.

### Step 9 — Final Validation

Ensure all items on the checklist pass.

---

## 20. Modifying Existing Code

1. Read existing implementation and tests.
2. Identify architectural boundaries.
3. Add/modify tests first.
4. Implement change and verify tests pass.
5. Refactor without altering public contracts unannounced.
6. Keep documentation up to date.

---

## 21. Documentation Synchronization

Documentation must reflect code implementation.

Verify before completing a task:

```text
[ ] Code matches documentation
[ ] Architecture documentation reflects actual code layout
[ ] Commands documented in README/AGENT.md work
[ ] AGENT.md is updated with any project rule changes

```

---

## 22. AGENT.md Maintenance

`AGENT.md` is a living document. It MUST be updated whenever project conventions, folder structure, testing practices, or rules evolve.

---

## 23. Forbidden Practices

Do not:

* Put business logic in HTTP handlers or database adapters.
* Access database drivers directly inside use cases.
* Import web or database packages inside `internal/domain`.
* Ignore returned errors (`_ = operation()`).
* Use global mutable variables or unchecked singletons.
* Skip TDD or unit tests.
* Leave `AGENT.md` or architectural documentation outdated.

---

## 24. Definition of Done

A task is complete only when:

```text
[ ] Expected behavior is covered by tests
[ ] TDD workflow was followed
[ ] `go test ./...` passes without errors
[ ] `golangci-lint run` passes cleanly
[ ] Hexagonal architecture boundaries are respected
[ ] Core layers remain framework- and DB-independent
[ ] Dependencies are explicitly injected
[ ] Code follows idiomatic Go standards
[ ] No secrets or credentials are hard-coded
[ ] Project documentation & AGENT.md are fully up to date

```

---

## 25. Final Decision Rules

Prioritize:

1. **Correctness**
2. **Business Rules Integrity**
3. **Testability**
4. **Simplicity & Idiomatic Go**
5. **Decoupling**

---

## 26. Server Instances & Port 8080 (Development Hygiene)

The app binds permanently to `:8080` (`http.ListenAndServe(":8080", mux)` in `main.go`).

Rules for any agent session or human developer testing the server locally:

1. **Before starting** the server, free the port if an old instance holds it:
   `fuser -k 8080/tcp` (or `pkill -f "grz"` for a previous build), and check with
   `ss -tln | grep 8080`.
2. **Never leave an instance running** at the end of a session. Explicitly kill
   it: `fuser -k 8080/tcp; pkill -f "/path/to/grz"` — an orphaned process keeps
   port 8080 occupied and silently breaks the next run (the startup log only
   shows "port 8080 already in use" failure at exit).
3. Prefer building a test binary in a scratch directory (e.g. `/tmp`) and
   running `./grz` there, so the project's `data/kb/` directory stays clean:
   test KBs must not pollute the real storage.
4. **After smoke tests**, verify the port is actually released
   (`ss -tln | grep 8080` returns nothing) before declaring the task complete.

---

## 27. Front-end : design system Nord, CSS moderne & ES modules (sans Tailwind)

L'interface Nodus est rendue côté serveur en HTML sémantique (gomponents)
et stylée par des feuilles CSS écrites à la main, complétées par des modules
JavaScript vanilla (ES modules). **Aucun framework CSS/JS, aucun CDN, aucune
classe utilitaire Tailwind, aucun htmx.** Les seules dépendances réseau sont
les polices, et elles sont self-hosted.

### Fichiers sources (embarqués via `go:embed`, servis par `web/assets.go`)

```text
web/assets/tokens.css      # variables Nord, reset, typographie, focus, scrollbar, reduced-motion, @font-face
web/assets/layout.css      # app shell (sidebar 240px, topbar 56px), tiroir mobile, tiroir KB, modales, palette, toasts
web/assets/components.css  # boutons, champs, segmentés, vues KB, lecteur, éditeur, journal, graphe, aide-mémoire, aide, .md, Chroma
web/assets/app.js          # entrée ES module : thème, sidebar mobile, palette ⌘K, raccourci ?, toasts, copie, confirmation inline, collage images, FSA local
web/assets/kb.js           # filtres multi-critères, tri, Split/Grille/Tableau, lecteur /kb/panel, tiroir
web/assets/editor.js       # éditeur unifié Incident/Note, onglets Édition/Aperçu, rendu Markdown serveur
web/assets/graph.js        # graphe SVG : couches, recherche, pan/zoom, glisser un nœud, libellés au zoom, voisinage, inspecteur
web/assets/journal.js      # composeur (type segmenté, sélecteur multi-KB), filtres d'historique
web/assets/cheatsheet.js   # aide-mémoire SAP : onglets catégories + recherche instantanée
web/assets/help/*.webp     # captures embarquées de la page d'aide (WebP, thème sombre, 1200 px de large)
web/assets/fonts/*.woff2   # Manrope (titres/marque), Plus Jakarta Sans (UI), JetBrains Mono (IDs/erreurs/tabular)
```

Captures sources de l'aide (PNG 1440 px non embarqués) : `docs/captures/aide/`.

Routes servies par `main.go` :

- `GET /assets/{name}` → `web.ServeAsset` (CSS/JS embarqués, `nosniff`, `no-cache`).
- `GET /assets/fonts/{name}` → `web.ServeFont` (polices embarquées, cache immuable).
- `GET /api/sidebar` → `web.SidebarHandler.Data` : compteurs navigation, raccourcis
  de tags (`cc_flow`, `sxmb`, …, `Sans tag`), fiches pour la palette ⌘K
  (titre, complétude, réponse à copier).
- `GET /cheatsheet` → `KBHandler.ShowCheatSheet` : vue Aide-mémoire SAP
  structurée depuis les notes de la KB `SAP-CHEAT-SHEET` (`html/pages/cheatsheet.go`,
  `ParseCheatSheet` + `PageCheatSheet`). Sans fiche source : état vide explicite.
- `GET /aide` → `HelpHandler.Page` : page d'aide utilisateur statique et
  versionnée en Go (`html/pages/help.go`, `PageHelp`) — sommaire ancré
  (`#help-toc`) et 10 sections illustrées par les captures embarquées.
- `GET /assets/help/{name}` → `HelpHandler.Asset` : sert les captures WebP
  embarquées (`web/help_handler.go`, `//go:embed assets/help/*.webp`,
  `Content-Type: image/webp`, `nosniff`, cache `immutable`). Tout nom absent
  de l'embed ou tentative de traversée répond 404.
- `GET /?sans_tag=1` → filtre serveur « Sans tag » (en plus de `?tag=` AND).

### Tokens Nord (`tokens.css` — source de vérité unique)

- `:root` = **Polar Night** sombre par défaut (`--bg`, `--surface`,
  `--surface-alt`, `--hover`, `--border`, `--border-subtle`, `--text-hi`,
  `--text`, `--muted`, `--accent`, `--accent-hover`, `--accent-soft`,
  `--accent-text`, `--frost`, `--on-accent`, `--code-bg`, `--code-text`,
  `--success`, `--warning`, `--danger`, `--danger-text`, `--success-soft`,
  `--warning-soft`, `--danger-soft`, `--radius-*`, `--sidebar-w: 240px`,
  `--topbar-h: 56px`, `--shadow-overlay`, `--ease-settle`).
- `[data-theme="light"]` = **Snow Storm** clair (mêmes clés, accents Frost
  assombris pour tenir AA). `--danger-text` est l'unique ajout au contrat
  initial : en sombre, `#e2868f` sur `--surface` ne tenait que 4.30:1 ;
  `--danger-text: #efa9b0` garantit >= 4.5:1 sur les surfaces ET `--code-bg`.
- `html/pages/palette.go` est le miroir Go de `tokens.css` ;
  `TestTokensCSSMatchesPalette` échoue à la moindre dérive.
  `TestTokensContrastAA` vérifie 4.5:1 pour chaque paire texte/fond employée
  dans les deux thèmes (y compris coloration Chroma sur `--code-bg`).
- **Aucune couleur hexadécimale en dur** hors `tokens.css` : les composants,
  SVG et états consomment `var(--*)`. `--danger`/`--success`/`--warning`
  restent décoratifs (bordures, fills) ; les textes utilisent `--danger-text`,
  `--text*`, `--accent-text`, `--success`, `--warning`, `--muted`.
- Thème appliqué sans FOUC : script inline `grz-theme-init` dans `<head>`
  AVANT les `<link rel="stylesheet">` (`localStorage grz-theme`, sinon
  `prefers-color-scheme`), bascule par `[data-theme-toggle]` dans
  `app.js` (sidebar : bouton unique « Snow Storm (Clair) / Polar Night
  (Sombre) » ; icônes seules sur mobile). Le libellé est synchronisé par
  `syncThemeControls` (`data-theme-name` / `data-theme-mode`).

### App Shell (`layout.go` + `layout.css`)

- Grille `.app-shell` : sidebar `240px` + main `minmax(0, 1fr)`. Sidebar
  sticky en desktop, tiroir coulissant sous `1024px` (`#sidebar-toggle`,
  overlay, `aria-expanded`, fermeture Échap, `inert` hors écran).
- Sidebar : marque Nodus (SVG `currentColor` + losange accent), déclencheur
  `Rechercher… ⌘K`, navigation (`Fiches KB` compteur, `Graphe`, `Journal`
  compteur, `Aide-mémoire SAP`, `Aide`, `aria-current="page"`), raccourcis de tags
  (`#sidebar-tags` rempli depuis `/api/sidebar`, compteurs mono tabular) :
  plafonnés aux 8 tags les plus fréquents (`SIDEBAR_TOP_TAGS`) + tag actif
  éventuel, bouton « Tous les tags (N) » / « Réduire les tags »
  (`aria-expanded`, `aria-controls`) pour dévoiler la liste complète dans
  `.sidebar-tags-list` qui défile en interne (`min-height` borné) afin de
  garder la navigation et le pied de sidebar visibles ; noms longs tronqués
  par ellipsis (`.tag-shortcut-name`, `title` au survol), filtre multi-tags
  actif reconnu (`activeTags.includes`) ; `Dossier local` (FSA,
  `data-local-block`), bascule de thème en pied.
- Topbar unique sticky `56px` : bouton menu mobile, fil d'Ariane
  `Nodus / <Vue> / <Sous-écran éventuel> / <Tag éventuel>`, icônes
  recherche/thème sur mobile, **un seul** CTA primaire `+ Nouvelle fiche`
  (`/kb/new`) — jamais dupliqué sidebar/en-tête.
- Tiroir KB global (`#kb-drawer`, `role="dialog"`, `aria-modal`, fermeture
  Échap/overlay/bouton, focus restitué), palette ⌘K (`#command-palette`,
  `role="dialog"`, pilotage ↑/↓/Entrée/Échap, raccourcis Ctrl/⌘+K, `/` et
  `?` pour ouvrir `/aide` hors champ de saisie),
  région toasts `#grz-toasts` (`role="status"`, `aria-live="polite"`).
- `html/pages/icons.go` centralise les SVG décoratifs (`aria-hidden`).

### Vues & comportements

- **Fiches KB (`/`)** : `PageAccueilWith` rend la barre d'outils (filtre live
  `#kb-filter`, contrôle segmenté d'état `data-status-filter` Toutes /
  Complètes / À compléter avec compteurs, tri `#kb-sort`, bascule
  Split/Grille/Tableau `data-view-target`), la ligne de résultats
  (`#kb-count`, note de filtre, `Réinitialiser`, `Recherche avancée`) puis
  `#kb-workspace[data-kb-view="split|grid|table"]` :
  - Split (défaut) : liste `#kb-list` (fiches `.kb-item`, `data-kb-open`,
    `data-search`, `data-status`, `data-sort-*`) + lecteur `#kb-reader-host`
    pré-rempli côté serveur pour la 1re fiche (fragment `PageKBDetailPanel`).
    `kb.js` recharge `/kb/panel?id=…` au clic sans rechargement et intercepte
    les wikilinks du lecteur. Les compteurs du contrôle d'état sont calculés
    une seule fois par identifiant (`data-kb-open`) : chaque fiche existant
    dans les trois vues (liste, grille, tableau), ils ne sont pas triplés.
  - Grille `#kb-grid` (cartes `.kb-card`, un seul niveau de surface, pied à
    filet, métadonnées texte nu) et Tableau `#kb-table` (en-têtes triables
    `data-sort-column`, lignes 44px, scroll horizontal interne).
  - Sur mobile (<1024px) et en Grille/Tableau desktop, le clic ouvre le
    tiroir (`nodusDrawer.openId` → `/kb/panel`). Sans JS, chaque item reste
    un lien natif `/kb/detail?id=…`.
  - Complétude : `kb.IsComplete` = Erreur + Notes + Résolution non vides.
    Doublons de symptôme : `kb.Duplicates` (clé = 1re ligne d'Erreur
    normalisée) calculé par `KBService.Detail` (`dto.KBDetail.Duplicates`),
    affiché en bandeau `--warning-soft` (`.kb-dup-warning`).
  - Lecteur (`kbReaderPanel`, partagé page détail / split / tiroir) : barre
    d'actions (ID, lien externe `k.Link` sinon ServiceNow, Wikilink
    `[[ID]]` copiable, Graphe `/kb/graph?node=ID`, Modifier), titre H1 +
    métadonnées en ligne (statut, module, tags, T-codes `/n` copiables,
    date), alerte doublon, sections `Symptôme / message d'erreur`
    (`--danger-soft`, `.kb-error-box`, Copier), `Notes & diagnostic`
    (Markdown), `Résolution & modèle de réponse` (Copier la réponse ; vide →
    `Compléter la fiche`), `Connexions & contexte` (liens sortants, fiches
    entrantes, mentions du journal, KB liées), suppression discrète en pied
    avec confirmation inline (`data-delete-trigger` / `-confirm` / `-cancel`).
- **Éditeur unifié (`/kb/new`, `/kb/new/quick`, `/kb/edit`)** :
  `editorPage` (kb_create.go) + `editor.js`. Bascule segmentée Incident SAP |
  Note libre (`data-editor-mode`), onglets Édition | Aperçu
  (`data-preview-target`, `#form-edit-pane` / `#form-preview-pane`), champs
  Identifiant (unique, `readonly` en édition), Module, T-codes, Message
  d'erreur (Incident) / Titre (Note), Tags, Lien externe, Notes (Markdown,
  collage d'images `data-image-paste`), Résolution (Incident). Les champs du
  mode masqué sont `hidden` + `disabled` (non soumis). Aperçu : Erreur en
  `textContent` mono (jamais Markdown), Notes/Résolution rendues par
  `POST /kb/local/render` (pipeline goldmark partagé). Validation : message
  `#reponse-serveur`, champ `.field-error`, message sous champ
  `[data-field-message-for]` synchronisé par `app.js`. Enregistrement local
  FSA proposé **uniquement** à la création (`data-local-block`,
  `#kb-local-save`, `data-local-save`), jamais sur `/kb/edit`.
- **Métadonnées optionnelles KB** : `KB.Titre`, `KB.Module`, `KB.TCodes`,
  `KB.Link` (zero ⇔ absents). `kbfile` les écrit en front matter seulement
  si renseignées (`titre:`, `module:`, `tcodes:`, `link:`) — une fiche
  historique garde exactement `tags: [...]`. `Module` est un **texte libre**
  (code SAP court, domaine ou libellé : `MM`, `Achats`,
  `Materials Management`…) : `NormalizeModule` ne fait que réduire les
  espaces, ne rejette rien et n'ajoute aucun préfixe ; l'affichage rend le
  texte tel quel (`moduleKB`), avec repli sur `moduleSAP(tags)` seulement si
  le champ est vide. Le formulaire d'édition ne préremplit jamais le champ
  depuis les tags ; côté bibliothèque locale, `/kb/local/parse` expose
  `module` (texte stocké, pour l'édition) séparément de `moduleLabel`
  (libellé affiché). `NormalizeModule`, `NormalizeTCodes`, `KBTCodes`
  (explicites + extraits, bornés à 3) vivent dans `internal/domain/kb`.
- **Graphe (`/kb/graph`)** : SVG inline rendu serveur (`graphEdges` /
  `graphNodes`, classes `.kg-*` stylées dans `components.css`) ; layout
  **force-directed déterministe** dans `html/pages/kb_graph_layout.go`
  (`graphLayout` : répulsion entre nœuds, attraction le long des arêtes,
  gravité centrale, résolution des collisions, positions bornées au viewBox,
  aucun aléa non seedé — rendu identique sans JS, testé par
  `kb_graph_layout_test.go`). La taille des marqueurs suit le degré
  (`graphNodePos.Extent`) et les nœuds les plus connectés portent
  `data-major="1"`. `graph.js` : couches `Tags` / `T-codes` / `Liens [[…]]`,
  recherche de nœud (`#graph-search` + `#graph-suggestions`), zoom
  boutons/molette, pan pointeur, **déplacement manuel d'un nœud** (glisser
  souris/stylet : marqueur, forme, libellé et arêtes incidentes suivent en
  direct ; le clic n'est pas déclenché après un glissement ; le tactile reste
  dédié au pan), libellés déclutterés au zoom d'ensemble
  (`data-graph-zoom-level="far"` posé sur le SVG : seuls les nœuds
  `data-major="1"` et le voisinage actif affichent leur label, tout reste
  visible sans JS), surlignage des voisins (`.kg-dim` = `opacity: .2`,
  `.kg-hot`), double-clic KB → fiche, tag → `/?tag=…`, T-code →
  `/kb/search?q=…`, inspecteur 320px (`#graph-inspection` : compteurs,
  détail, action, voisins cliquables), paramètre `?node=ID` pour focaliser
  un nœud.
- **Journal (`/journal`)** : `journal.js` pilote le composeur (type segmenté
  Note/Résolu/À suivre vers l'input caché `kind`, sélecteur multi-KB
  déployable `data-kb-multiselect` avec recherche et cases `name="kb"`) et
  les filtres d'historique (recherche `#journal-filter`, type
  `data-journal-kind-filter`, compteur `#journal-count`). Le premier ID coché
  est envoyé comme `kb` ; les suivants sont ajoutés en wikilinks `[[ID]]`
  dans le contenu au submit. Timeline groupée par date française
  (`.journal-day`, `data-journal-day`), suppression inline par jour.
  Édition legacy/structurée et recherche plein texte conservées.
- **Aide-mémoire SAP (`/cheatsheet`)** : `ParseCheatSheet` classe les
  sections `## N.` de `SAP-CHEAT-SHEET` en 5 catégories (Transactions
  essentielles, Achats PR/PO, Fournisseurs & Stocks, IDocs & Interfaces,
  Jointures & Cas pratiques) ; tableaux `.cheat-table`, codes de la 1re
  colonne copiables (`data-copy-code`), onglets + recherche instantanée
  `cheatsheet.js`.
- **Aide (`/aide`)** : page statique et versionnée en Go (`html/pages/help.go`
  + `web/help_handler.go`), jamais pilotée par une KB. Sommaire sticky
  `#help-toc` (ancres vers les 10 sections : prise en main, fiches, fiche
  détail, créer/éditer, liens/graphe, journal, recherches, aide-mémoire,
  bibliothèque locale, raccourcis), article `.help-article` (max 920 px),
  figures `.help-figure` avec capture WebP `loading="lazy"`,
  `decoding="async"`, dimensions explicites (`width`/`height` réelles) et
  `alt`/légende descriptifs. Les captures vivent dans `web/assets/help/*.webp`
  (Polar Night sombre uniquement, 1200 px de large, WebP q82, ~460 Kio au
  total), embarquées via `//go:embed` et servies par `/assets/help/{name}`
  avec `?v=<helpAssetVersion>` (cache immuable) — **toute recapture doit
  incrémenter `helpAssetVersion` dans `html/pages/help.go`**. Procédure de
  recapture : lancer un binaire de test dans un dossier scratch avec des
  données de démonstration anonymisées (jamais `data/kb` réel), captures
  headless Chrome 1440 px de large en `prefers-color-scheme: dark` (sans
  annotation ajoutée), PNG sources conservés dans `docs/captures/aide/`,
  redimensionnement à 1200 px puis WebP q82 dans `web/assets/help/`, mise à
  jour de `helpShots` (dimensions) et `helpUpdatedLabel`. Les tests
  (`html/pages/help_test.go`, `web/help_handler_test.go`) vérifient le
  sommaire, la présence/dimensions/alt de chaque capture, le format WebP,
  le poids, l'embed et le contrat palette/raccourci `?`. Sans JavaScript ou
  sur petit écran, le sommaire devient une liste de liens en ligne.
- **Palette ⌘K** (`app.js`) : commandes statiques (Nouvelle fiche, Note
  libre, Graphe, Journal, Aide-mémoire, Aide, Recherche avancée, vues Split /
  Grille / Tableau via `window.nodusSetView`, bascule de thème) + fiches KB
  depuis `/api/sidebar` (ouvrir `/kb/detail?id=…`, ou « Copier la réponse »
  si Résolution non vide). Pilotage clavier complet, focus rendu à la
  fermeture.
- **Bibliothèque locale FSA** (`app.js`, inchangée sur le contrat) :
  `showDirectoryPicker` + IndexedDB `grz-local-kb`, transformations
  `/kb/local/serialize|parse|render`, injection dans `#kb-list`, `#kb-grid`,
  `#kb-table-rows` (`[data-local-entry]`), lecteur/tiroir local, Modifier
  (`/kb/new?local=1&id=…`), Supprimer (`removeEntry`), bascule d'écriture
  locale interceptée en capture sur `form[data-local-save]`. Un filtre
  serveur actif (`data-server-filter="1"`) suspend l'injection.

### Règles front-end à respecter

- **Zéro classe utilitaire Tailwind** dans le HTML Go ; les tests
  (`TestAssetsNoTailwind`) échouent si `max-w-[`, `grid-cols-`, `text-g-`,
  `rounded-xl`, `hx-post`, etc. réapparaissent.
- **Zéro `window.alert` / `window.confirm`** : toasts (`window.grzToast` /
  `window.nodusToast`) et confirmations inline (`data-delete-*`).
- **Aucun `innerHTML` avec des données utilisateur** : texte via
  `textContent` ; seul le HTML Markdown rendu par le serveur
  (`/kb/local/render`, goldmark échappé) est injecté dans les zones `.md`.
- Animations 140–200 ms sur `transform`/`opacity` uniquement ;
  `@media (prefers-reduced-motion: reduce)` neutralise tout dans `tokens.css`.
- Cibles tactiles ≥ 40 px (`.btn`, `.seg-btn`, `.icon-btn`, `.input`,
  `.nav-item`, `.search-clear`, `.md-code-copy`…) ; `focus-visible` visible
  partout (`2px solid var(--frost)`).
- Pas de débordement horizontal à `320px`, `768px`, `1024px`, `1440px` :
  `min-width: 0` sur les conteneurs flex/grid, tableaux dans `.table-wrap`
  (`overflow-x: auto`), sidebar en tiroir sous `1024px`.
- **Validation avant livraison** : `go test ./...`, puis smoke test navigateur
  (console sans erreur, Échap opérationnel sur sidebar mobile / tiroir /
  palette, thèmes clair/sombre). Les tests front (`design_system_test.go`,
  `home_test.go`, `kb_detail_test.go`, `kb_form_test.go`, `kb_graph_test.go`,
  `journal_test.go`, `search_test.go`, `cheatsheet_test.go`, `help_test.go`,
  `web/help_handler_test.go`, `front_ui_test.go`, `local_kb_test.go`)
  couvrent les contrats ci-dessus.
- **Journal de la migration Nord** : `docs/plan-nord.md` (contexte historique
  de la passe précédente, partiellement superseded par la présente refonte).
