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
web                                          # inbound HTTP adapters (kb_handler, journal_handler, media_handler, kb_local_handler)
html/pages                                   # HTML presentation adapter (incl. image_paste.go / local_kb.go scripts)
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
texte nu (`KB… · SAP MM · 2026-11-04`, zéro pilule), fiche adaptative,
vue tableau dense optionnelle et un **drawer slide-over** pour le détail.

- **Métadonnées dérivées** (`html/pages/meta.go` + tests) : `Modified`
  (`kb.KB`, alimenté par `os.Stat` dans `md_repository.go` — rien n'est
  sérialisé dans le .md, zéro ⇔ date masquée) ; `moduleSAP(tags)` (tag
  court alphabétique 2-4 lettres → « SAP MM », tag « sap »/projet ignoré) ;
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
  goldmark partagée, IDs partagés fournis par `LocalKnownIDs` ;
  `pages.RenderMarkdownHTML` — l'Erreur n'emprunte jamais ce pipeline :
  trace brute rendue en mono côté client).
- **Script client** `html/pages/local_kb.go` (`grz-local`, injecté dans la
  barre locale de l'accueil et sous les formulaires de création — jamais
  dans le journal ni à l'édition partagée) : connexion du dossier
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

Le filtre instantané est 100 % client (`html/pages/home_search.go`) : le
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
- `html/pages/image_paste.go` : script inclus **uniquement** dans les pages
  de formulaire. Il insère un marqueur pendant l'envoi, le remplace par
  `![image](/media/<hash>.<ext>)`, désactive les boutons pendant l'upload
  et retire le marqueur en cas d'échec. Le surlignage de dépôt utilise un
  `outline` inline (`var(--g-sep)`) : aucune classe Tailwind nouvelle, donc
  pas de régénération CSS.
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

## 27. Local CSS Generation (Tailwind, No CDN)

The styles come from a **locally generated** stylesheet, embedded in the
binary via `go:embed` (`web/assets.go`, served at `GET /assets/tailwind.css`).
There is no Tailwind CDN or Node toolchain.

- Source of truth for colors: `html/pages/palette.go` (**Nord** Dark /
  Nord Light — Polar Night canvas `#2e3440` / surfaces `#3b4252` / élevées
  `#434c5e` / Frost accent `#81a1c1` avec encre sombre `#2e3440` ; en clair
  Snow Storm `#eceff4`, surfaces `#f8f9fc` / `#e5e9f0`, accents Frost
  assombris pour tenir AA). 29 tokens `g-*` (`g-warning` ajouté), dont les
  trois familles Chroma `g-syn-number`, `g-syn-fn`, `g-syn-type`. Every
  text/background pair is validated at 4.5:1 by
  `html/pages/contrast_test.go`.
  `tailwind.config.js` mirrors them — tests (`html/pages/palette_test.go`)
  fail if the two drift apart.
- **Composants du design system** (CSS inline dans `layout.go`, variables
  CSS `--g-*` uniquement, aucune couleur hex en dur) : `.nord-surface`,
  `.nord-btn-primary` (fond `g-accent`, texte `g-ink`), `.nord-btn-secondary`
  (surface `g-block` bordée), `.nord-btn-danger`, `.nord-input` (surface
  `g-widget`, focus cyan), `.kb-card` (carte bordée, hover ombre/translation),
  `#kb-drawer*`. Les pages et les clones JS (`local_kb.go`) utilisent ces
  classes plutôt que de réécrire les styles ad hoc ; rayons, easing et ombres
  sont des variables statiques (`--radius-sm/md/lg`, `--ease-settle`,
  `--shadow-card-hover`, `--shadow-drawer`). La feuille inline est chargée
  APRÈS Tailwind : une classe composant écrase les utilitaires de même
  spécificité (`.kb-card.hidden` neutralise bien la classe `hidden`).
  Le survol d'un bouton primaire (et du CTA navbar) conserve le fond
  `g-accent` : basculer sur `g-cyan` ferait tomber le texte `g-ink` à
  2.05:1 en thème clair. `.nord-input.nord-select.w-full { width: 100%; }`
  rétablit explicitement la pleine largeur des sélecteurs de recherche
  (classe `w-full`), tandis que `.nord-input.nord-select` seul reste en
  `width: auto` (sélecteurs compacts : tri d'accueil, composeur journal).
  Le bouton d'effacement natif WebKit des champs `type="search"` est masqué
  (`.nord-search::-webkit-search-cancel-button` /
  `::-webkit-search-decoration`) pour ne pas doubler le « × » custom de la
  command palette.
- **Journal de la migration Nord** : `docs/plan-nord.md` (fait / reste à
  faire, backlog B documenté hors périmètre A).
- Source of truth for typography: Plus Jakarta Sans (body) and JetBrains
  Mono (IDs `KB…`/`INC…`, SAP T-codes, tabular counters), variable fonts
  self-hosted in `web/assets/fonts/*.woff2` (`go:embed`, served at
  `GET /assets/fonts/{name}`, immutable cache). `@font-face` rules and the
  body font stack live in `layout.go`; `tailwind.config.js` maps
  `font-sans` / `font-mono` to the same families.
- Utility classes live inside Go source strings (`html/**`, `web/**`,
  `main.go`), scanned by the content globs in `tailwind.config.js`.
- **Any change adding or renaming a utility class in Go requires
  regenerating the stylesheet:**

  ```bash
  ./tools/build-css.sh          # one-shot generation (CLI standalone, pinned) — Linux
  ./tools/build-css.sh --watch  # watch mode during development
  ```

  ```powershell
  powershell -File tools/build-css.ps1   # same contract — Windows
  $env:CSS_WATCH = "1"; ...              # watch mode (PowerShell)
  ```

  The script caches the `tailwindcss` standalone CLI (no Node) in
  `$HOME/.cache/grz` and writes the minified output to
  `web/static/tailwind.css`, which is committed with the binary-side embed.
- Page-level styles (body, `.md` markdown sections, SVG graph) remain
  **inline** in `layout.go` / `kb_graph.go`, consuming `var(--g-*)` —
  do not hard-code hex colors in CSS strings; change the values in
  `palette.go` instead.

### Theming & Palette (Nord)

- Colors are **CSS variables** (`--g-*`), generated in the inline `<style>`
  by `layout.go` (`themeCSSRules`): `:root` = Nord Dark (default),
  `[data-theme="light"]` = Nord Light. `palette.go` holds both maps
  (`paletteDark`, `paletteLight`) — same 29-token set, tests fail on drift
  (`TestThemePalettes`, `TestLayoutThemeVarRules`).
- **Palette sémantique** : `:root` (Nord Dark) et `[data-theme="light"]`
  (Nord Light) déclarent les 12 variables `--color-*` (`background`,
  `surface`, `surface-elevated`, `text-primary`, `text-secondary`, `border`,
  `primary`, `primary-hover`, `success`, `warning`, `danger`, `info`) en
  plus des alias `--g-*` (mapping dans `palette.go`, `semanticAliasFor`).
  Les composants consomment `--g-*` ; les `--color-*` exposent la sémantique
  du thème (utile pour les nouveaux styles ou intégrations).
- Tailwind tokens in `tailwind.config.js` reference `var(--g-*)`; the theme
  is switched at runtime via `<html data-theme="light|dark">` set by the
  **anti-FOUC init script** (place it BEFORE the stylesheet link) and the
  navbar toggle (`#theme-toggle`, carré bordé `w-9 h-9`, persisté dans
  localStorage `grz-theme`). Default follows `prefers-color-scheme`.
  `#theme-toggle` ne déclare ni `background` ni `border` (les utilitaires
  portent le style). La navbar est éditoriale : marque « Nodus » sans
  sous-titre, item actif résolu par `isNavActive` (`/journal` couvre ses
  sous-routes, `/kb/graph` reste exact, `/` couvre l'accueil et les routes
  KB `/kb/detail`, `/kb/search`, `/kb/new`, `/kb/edit` sauf le graphe),
  souligné `after:bg-g-cyan`, CTA primaire `g-accent`
  avec « + » `aria-hidden`.
- SVG colors must go through **CSS classes** (`kg-edge`, `kg-dot`,
  `kg-label` set in the SVG stylesheet, colors `var(--g-*)`) — presentation
  attributes cannot use `var()`.
- Markdown code highlighting: goldmark-highlighting + Chroma in **classes
  mode** (`chromahtml.WithClasses(true)`, prefix `chroma-`) — never inline
  colors. Token-family colors live in the inline stylesheet (`.chroma-*`)
  and MUST use the `g-syn-*` tokens (`g-syn-keyword`, `g-syn-string`,
  `g-syn-comment`, `g-syn-error`, `g-syn-number`, `g-syn-fn`,
  `g-syn-type`) or `g-hi` — never `g-cyan`, `g-positive`, `g-text` or
  `g-negative-text`, which do not reach 4.5:1 on `g-code`.
  Extended families (kd/kt/fm/mb/…): update the rules in `layout.go` when a
  new lexer family shows up unstyled.

### Text Colors & Contrast (WCAG AA)

- Every text/background pair used by the UI MUST reach **4.5:1**
  (`html/pages/contrast_test.go`, `TestPaletteContrast`, both themes).
- Use `g-text` for body copy, excerpts, labels, placeholders, tags,
  secondary actions and empty-state mentions. `g-muted` / `g-subdue` are
  decorative only and MUST NOT be used as a text color.
- `g-accent` and `g-negative` are decorative tokens (SVG, borders, halos,
  fills). Any **text** using those hues MUST use `g-accent-text` /
  `g-negative-text`, which are tuned per theme for contrast.
- `g-ink` is reserved for text placed on `g-accent` (primary buttons).
- Read-only form fields use la surface élevée `g-block` + `g-text` +
  `cursor-not-allowed` ; les champs éditables portent `.nord-input`
  (surface `g-widget` définie par la CSS, focus cyan).
- **Nested surfaces use their own token.** `g-widget` is the card surface;
  never reuse it as the background of an element *inside* a card (that made
  `<code>`/`<pre>` invisible). Code surfaces use `g-code` plus a
  `1px solid var(--g-border)` outline; code text is `g-hi` (`g-text` falls
  under 4.5:1 on `g-code`). `html/pages/contrast_test.go`
  (`TestCodeSurfaceDistinctFromWidget`) guards against the regression.
  Le code inline porte un liseré discret `color-mix(var(--g-border), 55%)` ;
  les tableaux markdown utilisent un filet bas `border-bottom` uniquement.

### Form Errors: htmx Swap vs Native Fallback

htmx does **not** swap the target of a `4xx`/`5xx` response. Therefore:

- Request carries `HX-Request: true` → respond **200 + the message node
  only** so `#reponse-serveur` is replaced and the error is visible.
- Native POST (no JavaScript) → respond the **full pre-filled form page**
  with the validation message and the proper status (`400` invalid,
  `409` duplicate). Values already typed are preserved through
  `pages.FormulaireKB{Valeurs, Message}` and `PageKBCreateWith` /
  `PageKBEditWith`.
- Same rule for **navigation after a POST** (Create, Update, Delete via
  `web.redirectTo`): htmx → `200 + HX-Redirect` (the AJAX request would
  follow a 303 and stay on the current URL); native → `303`.
- The faulty field is flagged with the `.field-error` class (outline
  `var(--g-negative-text)`), removed on the first `input` event. Never
  inject an inline `#dc322f` outline: colors must follow the active theme.
- Labels are bound to controls (`for="field-<nom>"` / matching `id`), and a
  control carries exactly **one** `class` attribute (append modifiers to
  the class string, never emit a second `Class(...)`).
- Chaque `InputCustom` (`html/elements/form.go`) ajoute
  `<p class="field-message" data-field-message-for="field-<nom>"
  aria-live="polite">` sous le contrôle ; `uiActionsScript` y recopie le
  message de `#reponse-serveur` quand le champ porte `.field-error`, et
  l'efface à la première saisie.

### Finitions UI/UX front-only (passe A finalisée)

Périmètre strictement frontend (`html/**`, `web/static/tailwind.css`,
`tailwind.config.js`) : aucune modification de `main.go`, `internal/**` ni
`web/*.go`. Les fonctionnalités demandant de nouvelles données/contrats
backend sont documentées dans le backlog (`docs/plan-nord.md`) et non
simulées.

- **Navbar** (`html/elements/navbar.go`) : marque « Nodus » (logo monogramme
  N en réseau de nœuds 32×32 px, losange accentué au centre) sans sous-titre,
  nav `Accueil / Journal / Graphe` avec soulignement actif 2px Frost 1
  `#88C0D0` (`after:bg-g-cyan`), bascule Soleil/Lune 36×36 (`w-9 h-9`,
  `surface-elevated` + bordure, `aria-label`), CTA unique « Créer une KB »,
  conteneur `max-w-[1600px]` (hauteur `h-16` inchangée), menu mobile propre
  sous `md`. Le même cadre `max-w-[1600px] mx-auto px-6` est partagé par
  toutes les pages de contenu pour limiter les marges latérales vides.
- **Accueil** : masthead avec repère Frost `.kb-masthead-bar`, filet bas et
  synthèse en métriques texte nu `.console-metrics`/`.console-metric`
  (`countKBStats` + `kbMetrics`, valeurs mono tabular-nums et libellés
  accordés, aucune pilule), actions titre =
  Dossier local (remonté) + `+ Nouvelle KB libre`, bandeau informatif non
  bloquant si File System Access absent, recherche `flex-1` avec raccourci
  `/`, bouton d'effacement et compteur `affichées/total`, tri
  (`sortAttrs`, `sortScript`, `#kb-sort`, `data-sort-column`) sur `Plus
  récentes / Plus anciennes / Identifiant / Module / Titre`, bascule
  `Cartes / Tableau` icône+libellé, filtres tags avec compteurs
  (`tagCounts`), lien `Réinitialiser` dès qu'un filtre **ou une recherche**
  est actif, état vide dédié. Grille de cartes 1/2/3/4 colonnes
  (`xl:grid-cols-4`) pour occuper la largeur élargie.
- **Cartes KB** (`.kb-card` flex column 100 %, pied `margin-top:auto` +
  filet) : en-tête `ID · Module` + date `tabular-nums`, titre 2 lignes,
  extrait 2 lignes, repli italique (`cardTitle`/`cardExcerpt` : 1re ligne
  des Notes sinon « Sans titre renseigné »), pied tag mono sans pill + 1er
  T-code en `g-syn-type`, hover bordure Frost + ombre + translation `-1px`.
- **Tableau** (`kb_table.go`) : colonnes triables, lignes `h-11`, dates à
  droite `tabular-nums`, hover `surface-elevated`, clic ligne = tiroir,
  `overflow-x-auto`. Le clone local (`local_kb.go`) reproduit carte, ligne
  et fiche.
- **Tiroir / fiche** (`kb_detail.go`, `kb_panel.go`, `kb_drawer.go`, `md.go`) :
  en-tête fixe ID + module + bouton fermer ; actions `Modifier`,
  `Copier le lien` (`data-copy-link`), `Supprimer` avec **confirmation en
  ligne** (`.delete-form`, `[data-delete-trigger]`, `.delete-confirm`,
  `Confirmer` / `Annuler`) — plus aucun `window.confirm`, `onsubmit` ni
  `hx-confirm`. T-codes `/n` cliquables (`button.tcode-chip[data-tcode]`)
  copiant `/nCODE` avec retour `Copié` (`g-positive-text`). Sections
  `Erreur / Symptôme` (`g-negative-text`, trace mono, `Copier` via
  `[data-copy-pre]`), `Notes & cause racine` / `Résolution` (Chroma Nord,
  langage `md-code-lang` + `Copier` par bloc → `Copié`), `Fiches liées`
  (wikilinks sortants + entrants cliquables dans le tiroir), `Journal lié`
  (entrées du journal citant la KB, si présentes), `KB liées`.
- **Formulaires** (`form_preview.go`, `kb_create.go`) : bascule
  `Édition / Aperçu` (`data-preview-target="edit|preview"`, `aria-pressed`,
  panneaux `#form-edit-pane` / `#form-preview-pane`) ; l'aperçu rend le
  markdown via `POST /kb/local/render` (contrat local existant, aucune
  écriture) et affiche Erreur en mono. Script `grz-form-preview`.
- **Scripts globaux** (`layout.go`) : `uiActionsScript` délègue sur
  `document` copie de code/erreur/T-code/lien, confirmation inline,
  synchronisation `.field-message` et `window.grzToast(message, kind)` avec
  région accessible `#grz-toasts` (`toastRegion()`, `role="status"`,
  `aria-live="polite"`).
- **Journal & graphe** : journal avec `Nouvelle entrée`, carte
  `Aujourd'hui` + `<time>` `tabular-nums`, composeur inline (contenu
  markdown + collage d'images, type, KB liée), entrées enrichies groupées
  par date (heure `tabular-nums`, badge de type coloré + icône, KB liée
  cliquable) et notes legacy compactes sans badge superflu ; graphe avec
  légende visuelle (point KB, losange tag, carré T-code, filet, pointillé
  de lien explicite), panneau « Inspection du graphe », contrôles
  Tags/T-codes + zoom et état vide avec CTA.
- **Backlog B livré** : composeur journal enrichi + persistance
  (heure/type/KB liée, format v1 additif compatible legacy), liens wiki
  du journal résolus, rétroliens du journal sur les fiches KB, recherche
  plein texte, graphe Tag/T-code + inspection + contrôles. Les statistiques
  serveur agrégées restent non requises (synthèse calculée en Go). Captures
  de référence dark/light dans `docs/captures/nord/` (18 vues : accueil
  cartes/tableau, journal, recherche, graphe, formulaire, fiche code/tableau,
  tiroir). Voir `docs/plan-nord.md`.

### Lot A — titres/extraits texte brut & finitions (UI/UX)

- **Titres/extraits** : `PlainCardPreview` (`html/pages/card_text.go`) est la
  source unique côté serveur pour cartes, tableau, recherche et clone local
  (`title`/`excerpt`/`fallback` dans `POST /kb/local/parse`). L'Erreur reste
  une trace brute intacte ; seul le repli Notes (markdown) est nettoyé.
- **Copie locale** : le statut de l'accueil renvoie au bouton réellement rendu
  « Dossier local » (plus de mention « Connecter mon dossier »).
- **Navbar** : `isNavActive` conserve l'item actif sur les sous-routes
  (`/journal/...`, routes KB rattachées à Accueil, graphe exact).
- **Recherche** : le bouton d'effacement natif WebKit est masqué pour laisser
  le seul « × » custom.

### Lot B — graphe sans défilement horizontal (UI/UX)

- **Graphe sans scroll** (`html/pages/kb_graph.go`) : le conteneur du graphe
  est `nord-surface p-6` (plus d'`overflow-x-auto`) et le SVG
  `viewBox="0 0 1000 1000"` porte `w-full h-auto` (plus de `min-w-[720px]`) :
  le graphe s'adapte à la largeur disponible sans barre de défilement
  horizontale. Vérifié par `TestPageKBGraphNoScroll`.


