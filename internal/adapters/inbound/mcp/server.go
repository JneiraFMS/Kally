// Package mcp est l'adaptateur entrant MCP (Model Context Protocol) du
// domaine KB : il expose les cas d'usage de l'application (inbound.KBApplication)
// comme outils appelables par un agent IA. Aucune logique métier ni
// persistance ici : chaque outil traduit ses arguments en DTO applicatif,
// délègue au service puis formate le résultat.
package mcp

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"grz/internal/application"
	"grz/internal/application/dto"
	"grz/internal/application/ports/inbound"
	domainkb "grz/internal/domain/kb"
)

const (
	serverName     = "grz-kb"
	serverTitle    = "Nodus KB"
	serverVersion  = "1.0.0"
	idPrefix       = "KB"
	idSpace        = 10_000_000
	maxIDAttempts  = 100
	readToolsHint  = "Lecture seule."
	noDeleteNotice = "La suppression n'est pas exposée : utilisez l'interface web."
)

const serverInstructions = `Serveur MCP des fiches KB de Nodus (stockage Markdown local).
Outils : kb_search, kb_get, kb_list (lecture) ; kb_create, kb_update (écriture).
Règles :
- Toujours appeler kb_search avant kb_create pour éviter les doublons de symptôme.
- L'ID est facultatif à la création : s'il est omis, un ID "KB" + 7 chiffres est généré. Sinon il doit respecter [A-Za-z0-9_-]+ et être unique.
- Le champ erreur est une trace brute : jamais de Markdown ni de wikilink dedans.
- Les champs notes et resolution acceptent le Markdown et les wikilinks [[ID]] vers d'autres fiches.
- Les tags sont normalisés en minuscules sans espace (ex. mm, sd, sap).
- Les T-codes sont de la forme MM01 ou VA01 (le préfixe /n est toléré).
- kb_update est partiel : seuls les champs fournis sont modifiés ; envoyer une chaîne vide ou un tableau vide efface le champ.
- ` + noDeleteNotice

type adapter struct {
	app    inbound.KBApplication
	nextID func() (string, error)
}

// NewServer construit le serveur MCP exposant les outils KB au-dessus du
// port applicatif inbound.KBApplication.
func NewServer(app inbound.KBApplication) *sdk.Server {
	return newServer(&adapter{app: app, nextID: randomID})
}

func newServer(a *adapter) *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{
		Name:        serverName,
		Title:       serverTitle,
		Description: "Fiches de connaissance (KB) Nodus : recherche, lecture, création et mise à jour.",
		Version:     serverVersion,
	}, &sdk.ServerOptions{Instructions: serverInstructions})

	sdk.AddTool(server, &sdk.Tool{
		Name:        "kb_search",
		Title:       "Rechercher des fiches KB",
		Description: "Recherche plein texte (tous les termes requis, insensible casse/accents) dans l'ID, les tags, l'erreur, les notes et la résolution. Filtre tag optionnel en ET. Retourne les fiches correspondantes et les tags connus. " + readToolsHint,
		Annotations: readOnlyAnnotations(),
	}, a.search)

	sdk.AddTool(server, &sdk.Tool{
		Name:        "kb_get",
		Title:       "Lire une fiche KB",
		Description: "Retourne une fiche KB complète (erreur, notes, résolution, tags, métadonnées) avec ses KB liées, ses rétroliens [[...]], ses voisines, ses doublons de symptôme et ses mentions du journal. " + readToolsHint,
		Annotations: readOnlyAnnotations(),
	}, a.get)

	sdk.AddTool(server, &sdk.Tool{
		Name:        "kb_list",
		Title:       "Lister les fiches KB",
		Description: "Liste les fiches KB (résumé : id, titre, module, tags, T-codes, complétude, première ligne du symptôme). Filtre optionnel par tags en ET. " + readToolsHint,
		Annotations: readOnlyAnnotations(),
	}, a.list)

	sdk.AddTool(server, &sdk.Tool{
		Name:        "kb_create",
		Title:       "Créer une fiche KB",
		Description: "Crée une fiche KB dans le stockage partagé. Si id est omis un ID \"KB\" + 7 chiffres est généré. Retourne la fiche créée et les éventuels doublons de symptôme (IDs existants partageant la première ligne de l'erreur). " + noDeleteNotice,
		Annotations: &sdk.ToolAnnotations{
			ReadOnlyHint:    false,
			DestructiveHint: boolPtr(false),
			IdempotentHint:  false,
			OpenWorldHint:   boolPtr(false),
		},
	}, a.create)

	sdk.AddTool(server, &sdk.Tool{
		Name:        "kb_update",
		Title:       "Mettre à jour une fiche KB",
		Description: "Met à jour partiellement une fiche KB existante : seuls les champs fournis sont remplacés ; les champs omis sont conservés. Envoyer une chaîne vide ou un tableau vide efface explicitement le champ. Retourne la fiche mise à jour et ses doublons de symptôme.",
		Annotations: &sdk.ToolAnnotations{
			ReadOnlyHint:    false,
			DestructiveHint: boolPtr(true),
			IdempotentHint:  true,
			OpenWorldHint:   boolPtr(false),
		},
	}, a.update)

	return server
}

func readOnlyAnnotations() *sdk.ToolAnnotations {
	return &sdk.ToolAnnotations{
		ReadOnlyHint:    true,
		DestructiveHint: boolPtr(false),
		IdempotentHint:  true,
		OpenWorldHint:   boolPtr(false),
	}
}

func boolPtr(v bool) *bool { return &v }

// --- Entrées des outils ---

type searchInput struct {
	Query string `json:"query,omitempty" jsonschema:"texte libre multi-termes (tous requis) ; vide pour tout retourner"`
	Tag   string `json:"tag,omitempty" jsonschema:"filtre optionnel sur un tag (minuscules)"`
}

type getInput struct {
	ID string `json:"id" jsonschema:"identifiant de la fiche KB"`
}

type listInput struct {
	Tags []string `json:"tags,omitempty" jsonschema:"filtre optionnel par tags (tous requis)"`
}

type createInput struct {
	ID         string   `json:"id,omitempty" jsonschema:"identifiant facultatif (lettres chiffres tirets underscores) ; généré KB + 7 chiffres si omis"`
	Erreur     string   `json:"erreur,omitempty" jsonschema:"trace brute du message d'erreur ou symptôme (jamais de Markdown ni de wikilink)"`
	Notes      string   `json:"notes,omitempty" jsonschema:"notes et diagnostic en Markdown ; wikilinks [[ID]] autorisés"`
	Resolution string   `json:"resolution,omitempty" jsonschema:"résolution et modèle de réponse en Markdown ; wikilinks [[ID]] autorisés"`
	Tags       []string `json:"tags,omitempty" jsonschema:"tags de classification (normalisés en minuscules)"`
	Titre      string   `json:"titre,omitempty" jsonschema:"titre lisible de la fiche"`
	Module     string   `json:"module,omitempty" jsonschema:"module ou domaine libre (ex. Achats, Materials Management, MM)"`
	TCodes     []string `json:"tcodes,omitempty" jsonschema:"codes de transaction SAP (ex. MM01 VA01)"`
	Link       string   `json:"link,omitempty" jsonschema:"lien externe (ticket ServiceNow etc.)"`
}

type updateInput struct {
	ID         string    `json:"id" jsonschema:"identifiant de la fiche à modifier"`
	Erreur     *string   `json:"erreur,omitempty" jsonschema:"nouvelle trace brute ; omis = inchangé"`
	Notes      *string   `json:"notes,omitempty" jsonschema:"nouvelles notes Markdown ; omis = inchangé"`
	Resolution *string   `json:"resolution,omitempty" jsonschema:"nouvelle résolution Markdown ; omis = inchangé"`
	Tags       *[]string `json:"tags,omitempty" jsonschema:"nouveaux tags ; omis = inchangé ; [] efface les tags"`
	Titre      *string   `json:"titre,omitempty" jsonschema:"nouveau titre ; omis = inchangé"`
	Module     *string   `json:"module,omitempty" jsonschema:"nouveau module ou domaine libre ; omis = inchangé"`
	TCodes     *[]string `json:"tcodes,omitempty" jsonschema:"nouveaux T-codes ; omis = inchangé ; [] efface les T-codes"`
	Link       *string   `json:"link,omitempty" jsonschema:"nouveau lien externe ; omis = inchangé"`
}

// --- Sorties des outils ---

type kbRecord struct {
	ID         string   `json:"id"`
	Titre      string   `json:"titre,omitempty"`
	Module     string   `json:"module,omitempty"`
	Erreur     string   `json:"erreur,omitempty"`
	Notes      string   `json:"notes,omitempty"`
	Resolution string   `json:"resolution,omitempty"`
	Tags       []string `json:"tags"`
	TCodes     []string `json:"tcodes"`
	Link       string   `json:"link,omitempty"`
	Complete   bool     `json:"complete"`
	Modified   string   `json:"modified,omitempty"`
}

type kbSummary struct {
	ID       string   `json:"id"`
	Titre    string   `json:"titre,omitempty"`
	Module   string   `json:"module,omitempty"`
	Tags     []string `json:"tags"`
	TCodes   []string `json:"tcodes"`
	Complete bool     `json:"complete"`
	Symptome string   `json:"symptome,omitempty"`
}

type searchHit struct {
	KB    kbSummary `json:"kb"`
	Field string    `json:"field,omitempty"`
}

type searchOutput struct {
	Count     int         `json:"count"`
	Hits      []searchHit `json:"hits"`
	KnownTags []string    `json:"knownTags"`
}

type getOutput struct {
	KB               kbRecord          `json:"kb"`
	Related          []string          `json:"related"`
	Backlinks        []string          `json:"backlinks"`
	Neighbors        []string          `json:"neighbors"`
	Duplicates       []string          `json:"duplicates"`
	JournalBacklinks []journalBacklink `json:"journalBacklinks"`
}

type journalBacklink struct {
	Date    string `json:"date"`
	Time    string `json:"time,omitempty"`
	Kind    string `json:"kind"`
	KBLink  string `json:"kbLink,omitempty"`
	Content string `json:"content"`
}

type listOutput struct {
	Count int         `json:"count"`
	Items []kbSummary `json:"items"`
}

type mutateOutput struct {
	KB         kbRecord `json:"kb"`
	Duplicates []string `json:"duplicates"`
}

// --- Handlers ---

func (a *adapter) search(ctx context.Context, _ *sdk.CallToolRequest, in searchInput) (*sdk.CallToolResult, searchOutput, error) {
	page, err := a.app.Search(ctx, dto.KBSearchCriteria{Query: in.Query, Tag: in.Tag})
	if err != nil {
		return nil, searchOutput{}, err
	}
	hits := make([]searchHit, 0, len(page.Hits))
	for _, hit := range page.Hits {
		hits = append(hits, searchHit{KB: toSummary(hit.KB), Field: string(hit.Field)})
	}
	return nil, searchOutput{
		Count:     len(hits),
		Hits:      hits,
		KnownTags: cloneStrings(page.KnownTags),
	}, nil
}

func (a *adapter) get(ctx context.Context, _ *sdk.CallToolRequest, in getInput) (*sdk.CallToolResult, getOutput, error) {
	detail, err := a.app.Detail(ctx, in.ID)
	if err != nil {
		return nil, getOutput{}, err
	}
	backlinks := make([]journalBacklink, 0, len(detail.JournalBacklinks))
	for _, bl := range detail.JournalBacklinks {
		backlinks = append(backlinks, journalBacklink{
			Date:    bl.Date,
			Time:    bl.Item.Time,
			Kind:    string(bl.Item.Kind),
			KBLink:  bl.Item.KBLink,
			Content: bl.Item.Content,
		})
	}
	return nil, getOutput{
		KB:               toRecord(detail.KB),
		Related:          idsOf(detail.Related),
		Backlinks:        idsOf(detail.Backlinks),
		Neighbors:        idsOf(detail.Neighbors),
		Duplicates:       cloneStrings(detail.Duplicates),
		JournalBacklinks: backlinks,
	}, nil
}

func (a *adapter) list(ctx context.Context, _ *sdk.CallToolRequest, in listInput) (*sdk.CallToolResult, listOutput, error) {
	items, err := a.app.List(ctx, in.Tags...)
	if err != nil {
		return nil, listOutput{}, err
	}
	summaries := make([]kbSummary, 0, len(items))
	for _, item := range items {
		summaries = append(summaries, toSummary(item))
	}
	return nil, listOutput{Count: len(summaries), Items: summaries}, nil
}

func (a *adapter) create(ctx context.Context, _ *sdk.CallToolRequest, in createInput) (*sdk.CallToolResult, mutateOutput, error) {
	id := strings.TrimSpace(in.ID)
	if id == "" {
		generated, err := a.allocateID(ctx)
		if err != nil {
			return nil, mutateOutput{}, err
		}
		id = generated
	}
	created, err := a.app.Create(ctx, dto.KBInput{
		ID:         id,
		Erreur:     in.Erreur,
		Notes:      in.Notes,
		Resolution: in.Resolution,
		Tags:       strings.Join(in.Tags, ","),
		Titre:      in.Titre,
		Module:     in.Module,
		TCodes:     strings.Join(in.TCodes, " "),
		Link:       in.Link,
	})
	if err != nil {
		if errors.Is(err, application.ErrAlreadyExists) {
			return nil, mutateOutput{}, fmt.Errorf("l'identifiant %s existe déjà : utilisez kb_get ou kb_update, ou choisissez un autre id", id)
		}
		return nil, mutateOutput{}, err
	}
	dups, err := a.duplicates(ctx, created.ID)
	if err != nil {
		return nil, mutateOutput{}, err
	}
	return nil, mutateOutput{KB: toRecord(created), Duplicates: dups}, nil
}

func (a *adapter) update(ctx context.Context, _ *sdk.CallToolRequest, in updateInput) (*sdk.CallToolResult, mutateOutput, error) {
	current, err := a.app.Get(ctx, in.ID)
	if err != nil {
		return nil, mutateOutput{}, err
	}
	input := dto.KBInput{
		ID:         current.ID,
		Erreur:     current.Erreur,
		Notes:      current.Notes,
		Resolution: current.Resolution,
		Tags:       strings.Join(current.Tags, ","),
		Titre:      current.Titre,
		Module:     current.Module,
		TCodes:     strings.Join(current.TCodes, " "),
		Link:       current.Link,
	}
	if in.Erreur != nil {
		input.Erreur = *in.Erreur
	}
	if in.Notes != nil {
		input.Notes = *in.Notes
	}
	if in.Resolution != nil {
		input.Resolution = *in.Resolution
	}
	if in.Tags != nil {
		input.Tags = strings.Join(*in.Tags, ",")
	}
	if in.Titre != nil {
		input.Titre = *in.Titre
	}
	if in.Module != nil {
		input.Module = *in.Module
	}
	if in.TCodes != nil {
		input.TCodes = strings.Join(*in.TCodes, " ")
	}
	if in.Link != nil {
		input.Link = *in.Link
	}
	updated, err := a.app.Update(ctx, input)
	if err != nil {
		return nil, mutateOutput{}, err
	}
	dups, err := a.duplicates(ctx, updated.ID)
	if err != nil {
		return nil, mutateOutput{}, err
	}
	return nil, mutateOutput{KB: toRecord(updated), Duplicates: dups}, nil
}

// --- Helpers ---

func (a *adapter) duplicates(ctx context.Context, id string) ([]string, error) {
	items, err := a.app.List(ctx)
	if err != nil {
		return nil, err
	}
	return cloneStrings(domainkb.Duplicates(items, id)), nil
}

// allocateID génère un identifiant libre : le candidat est tiré par nextID
// puis rejeté s'il collisionne avec une KB existante.
func (a *adapter) allocateID(ctx context.Context) (string, error) {
	items, err := a.app.List(ctx)
	if err != nil {
		return "", err
	}
	taken := make(map[string]struct{}, len(items))
	for _, item := range items {
		taken[item.ID] = struct{}{}
	}
	for range maxIDAttempts {
		candidate, err := a.nextID()
		if err != nil {
			return "", fmt.Errorf("mcp: génération d'identifiant: %w", err)
		}
		if _, exists := taken[candidate]; !exists {
			return candidate, nil
		}
	}
	return "", errors.New("mcp: impossible de générer un identifiant libre")
}

// randomID retourne un identifiant de la forme KB + 7 chiffres aléatoires
// (convention des fiches existantes), sans garantie d'unicité : allocateID
// vérifie la collision.
func randomID() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(idSpace))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%07d", idPrefix, n.Int64()), nil
}

func toRecord(k domainkb.KB) kbRecord {
	rec := kbRecord{
		ID:         k.ID,
		Titre:      k.Titre,
		Module:     k.Module,
		Erreur:     k.Erreur,
		Notes:      k.Notes,
		Resolution: k.Resolution,
		Tags:       cloneStrings(k.Tags),
		TCodes:     cloneStrings(k.TCodes),
		Link:       k.Link,
		Complete:   domainkb.IsComplete(k),
	}
	if !k.Modified.IsZero() {
		rec.Modified = k.Modified.UTC().Format(time.RFC3339)
	}
	return rec
}

func toSummary(k domainkb.KB) kbSummary {
	return kbSummary{
		ID:       k.ID,
		Titre:    k.Titre,
		Module:   k.Module,
		Tags:     cloneStrings(k.Tags),
		TCodes:   cloneStrings(k.TCodes),
		Complete: domainkb.IsComplete(k),
		Symptome: symptomLine(k),
	}
}

func symptomLine(k domainkb.KB) string {
	for _, line := range strings.Split(k.Erreur, "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func idsOf(items []domainkb.KB) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}

// cloneStrings retourne toujours une slice non nil pour que le JSON expose
// [] plutôt que null.
func cloneStrings(values []string) []string {
	out := make([]string, len(values))
	copy(out, values)
	return out
}
