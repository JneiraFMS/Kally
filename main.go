package main

import (
	"log"
	"net/http"
	"path/filepath"

	"grz/internal/adapters/outbound/persistence"
	"grz/internal/application/usecases"
	"grz/web"
)

const (
	kbDataDir    = "data/kb"
	mediaDataDir = "data/media"
)

func main() {
	// Root de composition : les dépendances concrètes sont créées ici
	// puis injectées dans les adapters inbound.
	repo := persistence.NewMDRepository(kbDataDir)

	// Le journal partage le répertoire de stockage mais suit ses propres
	// conventions de fichiers (journal-<date>.md).
	journalRepo := persistence.NewMDJournalRepository(kbDataDir)
	kbApp := usecases.NewKBService(repo, journalRepo)
	kbHandler := web.NewKBHandler(kbApp)

	journalApp := usecases.NewJournalService(journalRepo, repo)
	journalHandler := web.NewJournalHandler(journalApp)

	// Images collées : stockage content-addressed, servi par un adapter
	// HTTP dédié (POST /media, GET /media/{name}).
	mediaRepo := persistence.NewLocalMediaRepository(mediaDataDir)
	mediaApp := usecases.NewMediaService(mediaRepo)
	mediaHandler := web.NewMediaHandler(mediaApp)

	// Bibliothèque locale (File System Access) : le serveur ne persiste
	// rien — il fournit des transformations sans état (sérialiser, analyser,
	// rendre) autour du codec internal/kbfile ; l'écriture des fichiers .md
	// vit dans le navigateur, dans le dossier choisi par l'utilisateur.
	kbLocalHandler := web.NewKBLocalHandler(kbApp)

	// Données de navigation (compteurs sidebar, raccourcis tags, palette ⌘K).
	sidebarHandler := web.NewSidebarHandler(kbApp, journalApp)

	// Page d'aide statique et captures embarquées (GET /aide).
	helpHandler := web.NewHelpHandler()

	mux := http.NewServeMux()

	// Feuilles de styles et modules JS embarqués (CSS moderne + ES modules
	// vanilla, aucune dépendance externe).
	mux.HandleFunc("GET /assets/{name}", web.ServeAsset)

	// Polices variables self-hosted (Manrope, Plus Jakarta Sans, JetBrains
	// Mono) : typographie complète sans dépendance réseau.
	mux.HandleFunc("GET /assets/fonts/{name}", web.ServeFont)

	// Captures embarquées de la page d'aide.
	mux.HandleFunc("GET /assets/help/{name}", helpHandler.Asset)

	// Données JSON de navigation / palette de commandes.
	mux.HandleFunc("GET /api/sidebar", sidebarHandler.Data)

	// Fragment du tiroir latéral et du lecteur split : détail d'une KB
	// injecté sans changement de page.
	mux.HandleFunc("GET /kb/panel", kbHandler.Panel)

	// Images collées dans les notes (markdown).
	mux.HandleFunc("POST /media", mediaHandler.Upload)
	mux.HandleFunc("GET /media/{name}", mediaHandler.Serve)

	// Bibliothèque locale : transformations sans état consommées par le
	// module JS local (aucune persistance serveur derrière ces POST).
	mux.HandleFunc("POST /kb/local/serialize", kbLocalHandler.Serialize)
	mux.HandleFunc("POST /kb/local/parse", kbLocalHandler.Parse)
	mux.HandleFunc("POST /kb/local/render", kbLocalHandler.Render)

	// Vue Fiches KB (split, grille, tableau) et aide-mémoire SAP.
	mux.HandleFunc("GET /{$}", kbHandler.Home)
	mux.HandleFunc("GET /cheatsheet", kbHandler.ShowCheatSheet)
	mux.HandleFunc("GET /aide", helpHandler.Page)

	// Journal (inspiré Logseq) : une note libre datée, plusieurs entrées.
	mux.HandleFunc("GET /journal", journalHandler.Page)
	mux.HandleFunc("GET /journal/search", journalHandler.Search)
	mux.HandleFunc("POST /journal/entry", journalHandler.AddEntry)
	mux.HandleFunc("GET /journal/new", journalHandler.ShowNewForm)
	mux.HandleFunc("POST /journal", journalHandler.Create)
	mux.HandleFunc("GET /journal/{date}", journalHandler.ShowEntry)
	mux.HandleFunc("GET /journal/{date}/edit", journalHandler.ShowEditForm)
	mux.HandleFunc("POST /journal/edit", journalHandler.UpdateEntry)
	mux.HandleFunc("POST /journal/delete", journalHandler.Delete)

	// Pages KB.
	mux.HandleFunc("GET /kb", kbHandler.List)
	mux.HandleFunc("GET /kb/graph", kbHandler.ShowGraph)
	mux.HandleFunc("GET /kb/search", kbHandler.Search)
	mux.HandleFunc("GET /kb/new", kbHandler.ShowNewForm)
	mux.HandleFunc("GET /kb/new/quick", kbHandler.ShowNewQuickForm)
	mux.HandleFunc("POST /kb", kbHandler.Create)
	mux.HandleFunc("POST /kb/quick", kbHandler.CreateQuick)
	mux.HandleFunc("GET /kb/detail", kbHandler.Detail)
	mux.HandleFunc("GET /kb/edit", kbHandler.ShowEditForm)
	mux.HandleFunc("POST /kb/edit", kbHandler.UpdateForm)
	mux.HandleFunc("POST /kb/delete", kbHandler.Delete)

	// Affiche où iront les fichiers .md (relatif au répertoire de lancement).
	absDir, err := filepath.Abs(kbDataDir)
	if err != nil {
		absDir = kbDataDir
	}
	log.Printf("Stockage des KB : %s", absDir)

	// Même logique pour les images collées.
	absMediaDir, err := filepath.Abs(mediaDataDir)
	if err != nil {
		absMediaDir = mediaDataDir
	}
	log.Printf("Stockage des images : %s", absMediaDir)

	// Lancement du serveur : une erreur est fatale et affichée.
	log.Println("Serveur démarré sur http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
