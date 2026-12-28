# Kally — Migration Design System Nord

> Journal de bord / plan de travail. Créé en mode Plan (28/12/2026), copié dans
> le dépôt (`docs/plan-nord.md`) lors de l'implémentation.
> Périmètre livré : **A — migration du thème Nord, restyle des composants
> existants et finitions UI/UX front-only**, puis **B — journal enrichi
> persistant, wikilinks et rétroliens du journal, recherche plein texte,
> graphe Tag/T-code avec inspection et contrôles, revue visuelle dark/light**.

## Contexte

L'application Kally est un serveur Go (architecture hexagonale, templates gomponents).
Les couleurs et styles vivent dans :

- `html/pages/palette.go` : `paletteDark` / `paletteLight` (29 tokens `g-*`,
  hexadécimaux) + palette sémantique `--color-*` (12 variables, alias `--g-*`).
- `html/pages/layout.go` : `themeCSSRules()` génère `:root` et `[data-theme="light"]`
  (variables `--color-*` + alias `--g-*`), puis `glanceBodyStyle` porte les règles
  inline (base, accessibilité, composants `.nord-*` / `.kb-card`, `.md`, Chroma,
  focus, `field-error`, `#theme-toggle`, `.fuzzy-loupe`, toasts, onglets d'aperçu,
  T-codes, confirmation en ligne).
- `tailwind.config.js` : mappe les classes `g-*` vers `var(--g-*)` ; feuille générée
  hors-ligne via `tools/build-css.sh` (Linux) / `tools/build-css.ps1` (Windows) vers
  `web/static/tailwind.css`, embarquée dans le binaire.
- `html/pages/kb_graph.go` : CSS SVG dédié (`kg-edge`, `kg-edge-link`, `kg-dot`, `kg-label`,
  `kg-hot`).
- `html/elements/navbar.go`, `html/elements/form.go`, `html/elements/bouton.go` : composants
  d'entrée.
- `html/pages/local_kb.go` : scripts clients qui **clonent le markup serveur** des cartes
  (`kbCard`), de la fiche (`PageKBDetailPanel`) et des lignes de tableau. Toute classe
  modifiée côté serveur doit être répercutée dans les clones JS.
- Tests sensibles aux valeurs/classeurs : `palette_test.go`, `contrast_test.go`,
  `theme_test.go`, `home_test.go`, `home_cards_test.go`, `kb_drawer_test.go`,
  `local_kb_test.go`, `navbar_test.go`, `md_test.go`, `md_table_test.go`, `form_test.go`,
  `front_ui_test.go`.

## Périmètre A — livré

### Passe 1 — Migration Nord

- Migration complète des couleurs vers la palette Nord (dark + light), 29 tokens
  `g-warning` inclus.
- Reprise des règles de base, accessibilité, rayons, transitions et `prefers-reduced-motion`.
- Restyle des composants existants via les classes/composants Nord.

### Passe 2 — Finitions UI/UX front-only

Périmètre strictement frontend : `html/**`, `web/static/tailwind.css`,
`tailwind.config.js`. **Aucune modification backend** (`main.go`, `internal/**`,
`web/*.go`, y compris `web/*_test.go`). Les fonctionnalités demandant de nouvelles
données/contrats backend sont documentées en backlog B et non simulées.

1. **Navbar** (`html/elements/navbar.go`) : marque « Kally » sans sous-titre, nav
   `Accueil / Journal / Graphe` avec soulignement actif 2px Frost 1 `#88C0D0`,
   bascule Soleil/Lune 36×36 (`surface-elevated` + bordure, `aria-label`), CTA
   unique « Créer une KB », conteneur `max-w-6xl`, menu mobile propre sous `md`.
2. **Accueil** : ligne de synthèse mono `tabular-nums` (`N fiches · N tags ·
   N modulées · N avec T-code`), actions titre = Dossier local (remonté) +
   `+ Nouvelle KB libre`, bandeau informatif non bloquant si FSA absent,
   recherche `flex-1` avec raccourci `/`, bouton d'effacement et compteur
   `affichées/total`, tri (`Plus récentes`, `Plus anciennes`, `Identifiant`,
   `Module`, `Titre`), bascule `Cartes / Tableau` icône+libellé, filtres tags
   avec compteurs, lien `Réinitialiser` dès qu'un filtre **ou une recherche**
   est actif, état vide dédié.
3. **Cartes KB** : `.kb-card` colonne flex 100 %, pied `margin-top:auto` + filet,
   en-tête `ID · Module` + date `tabular-nums`, titre et extrait 2 lignes, repli
   italique (1re ligne des Notes sinon « Sans titre renseigné »), pied tag mono
   sans pill + 1er T-code en `g-syn-type`, hover bordure Frost + ombre +
   translation `-1px`, état vide avec `Réinitialiser les filtres` + `Créer une KB`.
4. **Tableau** : colonnes triables, lignes `h-11`, dates à droite `tabular-nums`,
   hover `surface-elevated`, clic ligne = tiroir, `overflow-x-auto`.
5. **Tiroir / fiche** : en-tête fixe ID + module + bouton fermer carré ; actions
   `Modifier`, `Copier le lien`, `Supprimer` avec **confirmation en ligne**
   (remplace `window.confirm`, `onsubmit` et `hx-confirm`) ; T-codes `/n`
   cliquables copiant `/nCODE` avec retour `Copié` (`g-positive-text`) ; sections
   `Erreur / Symptôme` (`g-negative-text` + bloc mono + `Copier`), `Notes & cause
   racine` / `Résolution` (Chroma Nord + langage `md-code-lang` + `Copier` par
   bloc → `Copié`), `Fiches liées` (wikilinks sortants + entrants cliquables dans
   le tiroir), `KB liées` conservée. Le clone local (`local_kb.go`) est aligné
   sur le fragment serveur.
6. **Autres vues** : journal (`Nouvelle entrée`, carte `Aujourd'hui` + `<time>`
   `tabular-nums`, hover des lignes, suppression confirmée en ligne) ; graphe
   (légende visuelle point/tag/lien, état vide avec CTA, commentaire dupliqué
   retiré) ; formulaires KB / KB libre / journal (bascule `Édition / Aperçu` via
   `POST /kb/local/render`, `.field-error` + message sous champ `.field-message`,
   toasts accessibles `window.grzToast` + `#grz-toasts`, `prefers-reduced-motion`).

## Journal (fait / reste à faire)

| Date | Action | Statut |
|------|--------|--------|
| 28/12/2026 | Analyse du code, définition du périmètre A et du backlog B, création du journal | Fait |
| 28/12/2026 | Phase 0 — Tokens Nord (palette, tailwind.config, tests palette/contraste) | Fait |
| 28/12/2026 | Phase 1 — Feuille de base, composants `.nord-*`/`.kb-card`, restyle pages + clones JS | Fait |
| 28/12/2026 | Phase 2 — tests, vet, gofmt, régénération Tailwind, AGENTS.md | Fait (lint outil absent) |
| 28/12/2026 | Passe 2 points 1–6 — finitions front-only (navbar, accueil, cartes, tableau, tiroir/fiche, journal/graphe/formulaires) | Fait |
| 28/12/2026 | Tests des nouveaux marqueurs (`front_ui_test.go`, `form_test.go`), Tailwind régénéré, docs | Fait |
| 28/12/2026 | Option B — domaine journal `Day`/`Item` (`Kind`, heure, KB liée), codec `journalfile` v1 additif compatible legacy, repository/usecases/`POST /journal/entry` | Fait |
| 28/12/2026 | Option B — UI journal : composeur inline, entrées groupées par date (heure, badge type coloré, KB liée), recherche fuzzy étendue, wikilinks résolus via `KnownIDs`, édition legacy/structurée | Fait |
| 28/12/2026 | Option B — domaine `kb.BuildGraph` (nœuds KB/Tag/T-code), T-codes délégués au domaine, graphe étendu + panneau « Inspection du graphe » + contrôles Tags/T-codes/zoom | Fait |
| 28/12/2026 | Option B — tests, `go test ./...`, `go vet ./...`, `gofmt`, Tailwind régénéré, AGENTS.md | Fait |
| 28/12/2026 | Recherche journal plein texte serveur (`GET /journal/search`) : `domain/journal.Search` (multi-termes ET, accents/casse repliés, métadonnées), filtres type/KB, extraits surlignés, sans JS ; lien depuis `/journal` | Fait |
| 28/12/2026 | Rétroliens du journal : `domain/journal.Backlinks` (KB liée explicite ou wikilink `[[ID]]`, dédupliqués), `KBService.Detail` + DTO, section « Journal lié » de la fiche KB et du tiroir | Fait |
| 28/12/2026 | `golangci-lint` installé depuis la source, `golangci-lint run` propre (variable `tableHeaders` inutilisée retirée) | Fait |
| 28/12/2026 | Revue visuelle dark/light et 18 captures de référence dans `docs/captures/nord/` (placeholder d'accueil raccourci) | Fait |
| 28/12/2026 | Style console : masthead d'accueil (repère Frost, filet, métriques texte nu) et panneau « Inspection du graphe » (réticule, grille de compteurs, encadré de lecture) | Fait |

## Option B — livrée

### Journal

- [x] Composeur enrichi en tête de page (champ texte + collage d'images +
  sélecteur « Aucune KB liée » + sélecteur de type `Note` / `Résolu` /
  `À suivre` + bouton Ajouter) et **persistance** associée : domaine
  `internal/domain/journal` (`Day`, `Item`, `Kind`), codec
  `internal/journalfile` (legacy brut + v1 additif à marqueurs HTML comment,
  fallback legacy si en-tête corrompu, round-trip exact des fins de ligne),
  repository `MDJournalRepository`, use cases `Page`/`Entry`/`Create`/
  `AddItem`/`Update`/`Delete`, route `POST /journal/entry` (heure fournie
  par l'adapter).
- [x] Entrées groupées par date avec heure `tabular-nums`, badge de type
  coloré + icône (`g-positive-text` Résolu, `g-warning` À suivre, neutre
  Note), contenu markdown et KB liée cliquable ; notes legacy compactes sans
  heure ni badge superflu ; recherche fuzzy étendue (heure, type, KB liée,
  début de chaque entrée) ; édition structurée multi-entrées
  (`structured=1`, `item_count`, `item_<i>_{time,kind,kb,content}`).
- [x] Liens wiki du journal résolus côté serveur via `KnownIDs` (même rendu
  goldmark que les KB, liens morts inclus). Rétroliens du journal calculés
  par `domain/journal.Backlinks` (KB liée explicite `KBLink` ou wikilink
  `[[ID]]`, code et liens échappés ignorés, dédupliqués par entrée, jours
  récents d'abord) et rendus dans la section « Journal lié » de la fiche KB
  et du fragment du tiroir ; le graphe reste limité aux KB.
- [x] Recherche serveur plein texte dédiée (`GET /journal/search`) :
  `domain/journal.Search` (termes multiples en ET, repliage casse/accents,
  contenu + métadonnées date/heure/type/KB), filtres type et KB liée, extraits
  centrés sur la première correspondance avec `<mark class="journal-mark">`,
  formulaire GET fonctionnant sans JavaScript ; la recherche fuzzy client de
  `/journal` reste accessible via le lien « Recherche avancée ».

### Graphe

- [x] Nœuds Tag (losange) et T-code (carré) dérivés côté serveur :
  `kb.BuildGraph(kbs)` dans `internal/domain/kb/kbgraph.go`, T-codes dans
  `internal/domain/kb/tcodes.go` (délégation depuis `html/pages/meta.go`),
  arêtes KB–Tag, KB–T-code et liens `[[...]]` pointillés (plus d'arête
  directe KB–KB de tag).
- [x] Panneau « Inspection du graphe » (compteurs KB/tags/T-codes/liens, aide,
  détail au survol/clic en `aria-live`).
- [x] Contrôles Tags / T-codes / zoom ± / Réinitialiser, masqués sans
  JavaScript et révélés par le script.

### Statistiques serveur

- [x] Aucun endpoint requis : la ligne de synthèse de l'accueil reste calculée
  en Go dans `html/pages` à partir des KB rendues.

### Reste soldé

- [x] Rétroliens du journal sur les fiches KB (page détail et tiroir) :
  `internal/domain/journal/backlinks.go`, injection du `JournalRepository`
  dans `KBService`, `dto.KBDetail.JournalBacklinks`, section « Journal lié »
  partagée par `detailSections`. Le graphe ne couvre toujours que les KB et
  les fiches locales ne calculent pas ces rétroliens.
- [x] Statistiques serveur agrégées dédiées : **non requises**, aucun
  endpoint ajouté ; la synthèse de l'accueil reste calculée en Go.
- [x] Captures de référence et revue visuelle dark / light :
  `docs/captures/nord/` contient 18 vues JPG (accueil cartes/tableau,
  journal, recherche journal, graphe, formulaire, fiche avec code, fiche
  avec tableaux markdown, tiroir) pour les deux thèmes. La revue a relevé
  un placeholder d'accueil tronqué, raccourci en « Rechercher un ID,
  message ou tag… » ; aucun autre défaut bloquant relevé.
- [x] `golangci-lint run` : binaire 2.16.0 installé depuis la source dans
  `$(go env GOPATH)/bin`, 0 problème (suppression de `tableHeaders`, variable
  devenue inutilisée).

## Notes d'exécution

- TDD : chaque lot de code est accompagné de tests de palette, contraste ou
  markup (`html/pages/front_ui_test.go`, `html/elements/form_test.go`).
- La feuille inline (`layout.go`) est chargée après Tailwind : les règles
  composants `.nord-*`/`.kb-card` écrasent les utilitaires de même spécificité ;
  `.kb-card.hidden` neutralise bien la classe `hidden` du moteur fuzzy. Les
  composants à affichage flex/inline-flex masqués ont leur propre règle
  `.hidden` explicite (`.delete-confirm`, `.form-preview-pane`, `.local-bar`).
- Ne pas mettre `.nord-btn-*` sur un élément portant `hidden` (le CTA navbar
  garde des utilitaires pour que `hidden sm:inline-flex` fonctionne).
- Toute classe utilitaire ajoutée/renommée impose de régénérer
  `web/static/tailwind.css` (`powershell -File tools/build-css.ps1`).
- Le script d'aperçu des formulaires réutilise le contrat local existant
  `POST /kb/local/render` (aucune écriture, aucune nouvelle route).
- Option B : `data/kb/*.md` et `internal/kbfile` sont inchangés ; un
  `journal-<date>.md` legacy (note simple sans métadonnées) reste lu et
  réécrit en markdown brut, jamais migré ; le format structuré v1 est
  additif (`<!-- kally-journal:1 -->` + marqueurs `<!-- kally-entry: ... -->`)
  avec repli legacy si l'en-tête est corrompu.
- La suppression passe par une confirmation en ligne (`.delete-form`,
  `[data-delete-trigger]`, `.delete-confirm`, `[data-delete-cancel]`) gérée
  par `uiActionsScript` ; ne jamais réintroduire `window.confirm`, `onsubmit`
  ou `hx-confirm`.
- `text-g-muted` / `text-g-subdue` restent proscrits comme couleur de texte
  (décoratifs uniquement) ; `g-accent` / `g-negative` en texte ⇒
  `g-accent-text` / `g-negative-text`.
