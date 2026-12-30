package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"grz/internal/adapters/outbound/persistence"
	"grz/internal/application/usecases"
)

type testEnv struct {
	dir    string
	client *sdk.ClientSession
}

func newTestEnv(t *testing.T, opts ...func(*adapter)) *testEnv {
	t.Helper()
	dir := t.TempDir()
	app := usecases.NewKBService(
		persistence.NewMDRepository(dir),
		persistence.NewMDJournalRepository(dir),
	)
	a := &adapter{app: app, nextID: randomID}
	for _, opt := range opts {
		opt(a)
	}
	srv := newServer(a)

	serverTransport, clientTransport := sdk.NewInMemoryTransports()
	ctx := context.Background()
	serverSession, err := srv.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("Connect serveur: %v", err)
	}
	client := sdk.NewClient(&sdk.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("Connect client: %v", err)
	}
	t.Cleanup(func() {
		_ = clientSession.Close()
		_ = serverSession.Close()
	})
	return &testEnv{dir: dir, client: clientSession}
}

func callTool(t *testing.T, cs *sdk.ClientSession, name string, args map[string]any) *sdk.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s): %v", name, err)
	}
	return res
}

func toolErrorText(res *sdk.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*sdk.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func decodeOutput[T any](t *testing.T, res *sdk.CallToolResult) T {
	t.Helper()
	if res.IsError {
		t.Fatalf("outil en erreur inattendue: %s", toolErrorText(res))
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured content: %v", err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal structured content: %v (raw=%s)", err, raw)
	}
	return out
}

func TestServerExposesKBToolsWithoutDelete(t *testing.T) {
	env := newTestEnv(t)

	res, err := env.client.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	tools := map[string]*sdk.Tool{}
	for _, tool := range res.Tools {
		tools[tool.Name] = tool
	}
	for _, name := range []string{"kb_search", "kb_get", "kb_list", "kb_create", "kb_update"} {
		if _, ok := tools[name]; !ok {
			t.Errorf("outil %s manquant", name)
		}
	}
	if _, ok := tools["kb_delete"]; ok {
		t.Error("kb_delete ne doit pas être exposé en v1")
	}
	for _, name := range []string{"kb_search", "kb_get", "kb_list"} {
		if tool := tools[name]; tool != nil && (tool.Annotations == nil || !tool.Annotations.ReadOnlyHint) {
			t.Errorf("%s doit être annoté readOnlyHint", name)
		}
	}
	if tool := tools["kb_create"]; tool != nil {
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint {
			t.Error("kb_create ne doit pas être readOnlyHint")
		} else if tool.Annotations.DestructiveHint == nil || *tool.Annotations.DestructiveHint {
			t.Error("kb_create ne doit pas être destructif")
		}
	}
	if tool := tools["kb_update"]; tool != nil {
		if tool.Annotations == nil || tool.Annotations.ReadOnlyHint {
			t.Error("kb_update ne doit pas être readOnlyHint")
		} else if tool.Annotations.DestructiveHint == nil || !*tool.Annotations.DestructiveHint {
			t.Error("kb_update doit être marqué destructif (écrase des champs existants)")
		}
	}
}

func TestKBCreatePersistsAutoIDAndNormalizesFields(t *testing.T) {
	env := newTestEnv(t)

	out := decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"erreur":     "Division par zéro\nligne 2",
		"notes":      "Voir le programme ZDIV",
		"resolution": "Contrôler le diviseur",
		"tags":       []string{"SAP", "mm"},
		"titre":      "Division par zéro",
		"module":     "  Materials   Management ",
		"tcodes":     []string{"/nME22N", "va01", "bogus"},
		"link":       "https://example.test/incident/1",
	}))

	if !regexp.MustCompile(`^KB\d{7}$`).MatchString(out.KB.ID) {
		t.Fatalf("ID généré inattendu: %q", out.KB.ID)
	}
	if !out.KB.Complete {
		t.Error("la fiche créée devrait être complète")
	}
	if got, want := strings.Join(out.KB.Tags, ","), "sap,mm"; got != want {
		t.Errorf("tags = %q, want %q", got, want)
	}
	if got, want := strings.Join(out.KB.TCodes, ","), "ME22N,VA01"; got != want {
		t.Errorf("tcodes = %q, want %q", got, want)
	}
	if out.KB.Module != "Materials Management" {
		t.Errorf("module = %q, want Materials Management (texte libre nettoyé)", out.KB.Module)
	}
	if len(out.Duplicates) != 0 {
		t.Errorf("duplicates = %v, want vide", out.Duplicates)
	}

	path := filepath.Join(env.dir, out.KB.ID+".md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("fichier .md non écrit: %v", err)
	}
	content := string(raw)
	for _, want := range []string{"# " + out.KB.ID, "## Notes", "Voir le programme ZDIV", "## Résolution", "Contrôler le diviseur"} {
		if !strings.Contains(content, want) {
			t.Errorf("fichier .md sans %q:\n%s", want, content)
		}
	}
}

func TestKBCreateUsesProvidedIDAndRejectsDuplicate(t *testing.T) {
	env := newTestEnv(t)

	out := decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"id":     "INC-42",
		"erreur": "Bug X",
	}))
	if out.KB.ID != "INC-42" {
		t.Fatalf("ID = %q, want INC-42", out.KB.ID)
	}

	res := callTool(t, env.client, "kb_create", map[string]any{
		"id":     "INC-42",
		"erreur": "Autre bug",
	})
	if !res.IsError {
		t.Fatal("créer un ID existant doit échouer")
	}
	if text := toolErrorText(res); !strings.Contains(text, "INC-42") {
		t.Errorf("message d'erreur sans l'ID: %q", text)
	}

	res = callTool(t, env.client, "kb_create", map[string]any{
		"id":     "INC-43",
		"erreur": "Bug Y",
		"tags":   []string{"tag invalide!"},
	})
	if !res.IsError {
		t.Fatal("un tag invalide doit échouer")
	}
}

func TestKBCreateReportsDuplicateSymptom(t *testing.T) {
	env := newTestEnv(t)

	decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"id":     "KB-A",
		"erreur": "Erreur commune\nstack trace",
	}))
	out := decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"id":     "KB-B",
		"erreur": "  erreur commune  ",
	}))
	if len(out.Duplicates) != 1 || out.Duplicates[0] != "KB-A" {
		t.Fatalf("duplicates = %v, want [KB-A]", out.Duplicates)
	}
}

func TestKBGetReturnsFullRecordAndLinks(t *testing.T) {
	env := newTestEnv(t)

	decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"id":    "KB-A",
		"notes": "Voir [[KB-B]] pour le contexte",
		"tags":  []string{"mm"},
	}))
	decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"id":    "KB-B",
		"notes": "Base de connaissance",
		"tags":  []string{"mm"},
	}))

	out := decodeOutput[getOutput](t, callTool(t, env.client, "kb_get", map[string]any{"id": "KB-B"}))
	if out.KB.ID != "KB-B" || out.KB.Notes != "Base de connaissance" {
		t.Errorf("fiche inattendue: %+v", out.KB)
	}
	if len(out.Backlinks) != 1 || out.Backlinks[0] != "KB-A" {
		t.Errorf("backlinks = %v, want [KB-A]", out.Backlinks)
	}
	if len(out.Neighbors) != 1 || out.Neighbors[0] != "KB-A" {
		t.Errorf("neighbors = %v, want [KB-A]", out.Neighbors)
	}
	if len(out.Duplicates) != 0 {
		t.Errorf("duplicates = %v, want vide", out.Duplicates)
	}

	res := callTool(t, env.client, "kb_get", map[string]any{"id": "INCONNU"})
	if !res.IsError {
		t.Fatal("kb_get sur un ID inconnu doit échouer")
	}
}

func TestKBSearchAndList(t *testing.T) {
	env := newTestEnv(t)

	decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"id":    "KB-A",
		"notes": "Mouvement de stock avec MB51",
		"tags":  []string{"mm"},
	}))
	decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"id":     "KB-B",
		"erreur": "Commande VA01 bloquée",
		"tags":   []string{"sd"},
	}))

	out := decodeOutput[searchOutput](t, callTool(t, env.client, "kb_search", map[string]any{
		"query": "mouvement",
	}))
	if out.Count != 1 || len(out.Hits) != 1 || out.Hits[0].KB.ID != "KB-A" {
		t.Fatalf("recherche mouvement = %+v", out)
	}
	if out.Hits[0].Field != "notes" {
		t.Errorf("field = %q, want notes", out.Hits[0].Field)
	}
	if len(out.KnownTags) != 2 {
		t.Errorf("knownTags = %v, want [mm sd]", out.KnownTags)
	}

	out = decodeOutput[searchOutput](t, callTool(t, env.client, "kb_search", map[string]any{
		"query": "va01",
		"tag":   "mm",
	}))
	if out.Count != 0 {
		t.Errorf("filtre tag AND non respecté: %+v", out)
	}
	out = decodeOutput[searchOutput](t, callTool(t, env.client, "kb_search", map[string]any{
		"query": "va01",
		"tag":   "sd",
	}))
	if out.Count != 1 || out.Hits[0].KB.ID != "KB-B" {
		t.Errorf("recherche va01/sd = %+v", out)
	}

	listed := decodeOutput[listOutput](t, callTool(t, env.client, "kb_list", map[string]any{}))
	if listed.Count != 2 {
		t.Errorf("kb_list sans filtre count = %d, want 2", listed.Count)
	}
	listed = decodeOutput[listOutput](t, callTool(t, env.client, "kb_list", map[string]any{
		"tags": []string{"MM"},
	}))
	if listed.Count != 1 || listed.Items[0].ID != "KB-A" {
		t.Errorf("kb_list tags=[MM] = %+v", listed)
	}
}

func TestKBUpdateAppliesPartialChanges(t *testing.T) {
	env := newTestEnv(t)

	decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"id":         "KB-U",
		"erreur":     "Erreur initiale",
		"notes":      "Notes initiales",
		"resolution": "Résolution initiale",
		"tags":       []string{"mm", "sd"},
		"titre":      "Titre initial",
		"module":     "MM",
		"tcodes":     []string{"ME22N"},
		"link":       "https://example.test/1",
	}))

	decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_update", map[string]any{
		"id":         "KB-U",
		"resolution": "Résolution corrigée",
	}))

	got := decodeOutput[getOutput](t, callTool(t, env.client, "kb_get", map[string]any{"id": "KB-U"}))
	if got.KB.Resolution != "Résolution corrigée" {
		t.Errorf("resolution = %q", got.KB.Resolution)
	}
	if got.KB.Erreur != "Erreur initiale" || got.KB.Notes != "Notes initiales" {
		t.Errorf("champs omis perdus: %+v", got.KB)
	}
	if len(got.KB.Tags) != 2 || got.KB.Tags[0] != "mm" || got.KB.Tags[1] != "sd" {
		t.Errorf("tags = %v, want [mm sd]", got.KB.Tags)
	}
	if got.KB.Titre != "Titre initial" || got.KB.Module != "MM" || got.KB.Link != "https://example.test/1" {
		t.Errorf("métadonnées perdues: %+v", got.KB)
	}
	if len(got.KB.TCodes) != 1 || got.KB.TCodes[0] != "ME22N" {
		t.Errorf("tcodes = %v, want [ME22N]", got.KB.TCodes)
	}

	decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_update", map[string]any{
		"id":    "KB-U",
		"titre": "",
		"tags":  []string{},
	}))
	got = decodeOutput[getOutput](t, callTool(t, env.client, "kb_get", map[string]any{"id": "KB-U"}))
	if got.KB.Titre != "" {
		t.Errorf("titre non effacé: %q", got.KB.Titre)
	}
	if len(got.KB.Tags) != 0 {
		t.Errorf("tags non effacés: %v", got.KB.Tags)
	}
	if got.KB.Notes != "Notes initiales" {
		t.Errorf("notes perdues après effacement: %q", got.KB.Notes)
	}

	res := callTool(t, env.client, "kb_update", map[string]any{"id": "INCONNU", "notes": "x"})
	if !res.IsError {
		t.Fatal("kb_update sur un ID inconnu doit échouer")
	}
}

func TestKBCreateRetriesGeneratedIDOnCollision(t *testing.T) {
	ids := []string{"KB0000001", "KB0000001", "KB0000042"}
	next := func() (string, error) {
		id := ids[0]
		ids = ids[1:]
		return id, nil
	}
	env := newTestEnv(t, func(a *adapter) { a.nextID = next })

	decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"id":     "KB0000001",
		"erreur": "Fiche existante",
	}))
	out := decodeOutput[mutateOutput](t, callTool(t, env.client, "kb_create", map[string]any{
		"erreur": "Nouvelle fiche",
	}))
	if out.KB.ID != "KB0000042" {
		t.Fatalf("ID = %q, want KB0000042 (collision ignorée)", out.KB.ID)
	}
}
