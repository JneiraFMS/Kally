// Commande grz-mcp : serveur MCP stdio (Model Context Protocol) permettant
// à un agent IA de rechercher, lire, créer et mettre à jour les fiches KB
// stockées dans le répertoire Markdown local.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"grz/internal/adapters/inbound/mcp"
	"grz/internal/adapters/outbound/persistence"
	"grz/internal/application/usecases"
)

const defaultKBDir = "data/kb"

func main() {
	kbDir := flag.String("kb-dir", defaultKBDir, "répertoire des fiches KB Markdown (relatif au répertoire de lancement ou absolu)")
	flag.Parse()

	if err := serve(context.Background(), *kbDir, os.Stdin, os.Stdout); err != nil {
		log.Fatalf("serveur MCP: %v", err)
	}
}

// serve compose les dépendances (même racine que main.go) et sert le
// protocole MCP sur stdin/stdout. Les logs éventuels passent par stderr
// (log par défaut) : stdout est réservé au flux JSON-RPC.
func serve(ctx context.Context, kbDir string, stdin io.Reader, stdout io.Writer) error {
	repo := persistence.NewMDRepository(kbDir)
	journalRepo := persistence.NewMDJournalRepository(kbDir)
	app := usecases.NewKBService(repo, journalRepo)
	server := mcp.NewServer(app)

	transport := &sdk.IOTransport{
		Reader: io.NopCloser(stdin),
		Writer: nopWriteCloser{stdout},
	}
	if err := server.Run(ctx, transport); err != nil {
		return fmt.Errorf("exécution du serveur: %w", err)
	}
	return nil
}

type nopWriteCloser struct {
	io.Writer
}

func (nopWriteCloser) Close() error { return nil }
