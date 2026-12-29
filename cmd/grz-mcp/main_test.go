package main

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestServeExposesKBToolsOverIO(t *testing.T) {
	dir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// client -> serveur
	toServerR, toServerW := io.Pipe()
	// serveur -> client
	fromServerR, fromServerW := io.Pipe()

	errCh := make(chan error, 1)
	go func() {
		errCh <- serve(ctx, dir, toServerR, fromServerW)
	}()

	client := sdk.NewClient(&sdk.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(ctx, &sdk.IOTransport{Reader: fromServerR, Writer: toServerW}, nil)
	if err != nil {
		cancel()
		t.Fatalf("Connect client: %v", err)
	}

	res, err := session.CallTool(ctx, &sdk.CallToolParams{
		Name: "kb_create",
		Arguments: map[string]any{
			"erreur": "Erreur via stdio",
			"notes":  "Notes via stdio",
			"tags":   []string{"mm"},
		},
	})
	if err != nil {
		t.Fatalf("CallTool kb_create: %v", err)
	}
	if res.IsError {
		t.Fatalf("kb_create en erreur: %+v", res.Content)
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out struct {
		KB struct {
			ID string `json:"id"`
		} `json:"kb"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v (%s)", err, raw)
	}
	if !regexp.MustCompile(`^KB\d{7}$`).MatchString(out.KB.ID) {
		t.Fatalf("ID généré inattendu: %q", out.KB.ID)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != out.KB.ID+".md" {
		t.Fatalf("fichiers créés = %v, want [%s.md]", entries, out.KB.ID)
	}

	_ = session.Close()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("serve s'est terminé en erreur: %v", err)
		}
	case <-time.After(3 * time.Second):
		cancel()
		t.Fatal("serve ne s'est pas arrêté après la déconnexion du client")
	}
}
