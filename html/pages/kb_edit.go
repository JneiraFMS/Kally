package pages

import (
	"strings"

	kb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
)

// PageKBEdit affiche l'éditeur unifié pré-rempli pour une fiche existante.
func PageKBEdit(currentPath string, k kb.KB) gomponents.Node {
	return PageKBEditWith(currentPath, k.ID, FormulaireKB{Valeurs: kbValues(k)})
}

// PageKBEditWith affiche l'éditeur de modification en conservant les
// valeurs saisies et le message de validation (flux sans JavaScript).
func PageKBEditWith(currentPath, id string, form FormulaireKB) gomponents.Node {
	valeurs := map[string]string{}
	for k, v := range form.Valeurs {
		valeurs[k] = v
	}
	valeurs["id"] = id
	fallback := "incident"
	if valeurs["mode"] == "" {
		if strings.TrimSpace(valeurs["titre"]) != "" && strings.TrimSpace(valeurs["erreur"]) == "" && strings.TrimSpace(valeurs["resolution"]) == "" {
			fallback = "note"
		}
	} else {
		fallback = valeurs["mode"]
	}
	return editorPage(currentPath, "Modifier "+id, "/kb/edit", "Enregistrer les modifications",
		FormulaireKB{Valeurs: valeurs, Message: form.Message}, true, fallback)
}

// kbValues regroupe les valeurs éditables d'une KB, indexées par name.
func kbValues(k kb.KB) map[string]string {
	module := kb.NormalizeModule(k.Module)
	if module == "" {
		module = strings.TrimPrefix(moduleSAP(k.Tags), "SAP ")
	}
	return map[string]string{
		"id":         k.ID,
		"erreur":     k.Erreur,
		"notes":      k.Notes,
		"resolution": k.Resolution,
		"tags":       strings.Join(k.Tags, " "),
		"titre":      k.Titre,
		"module":     module,
		"tcodes":     strings.Join(k.TCodes, ", "),
		"link":       k.Link,
		"mode":       modeForKB(k),
	}
}

// modeForKB choisit le mode initial de l'éditeur pour une fiche existante.
func modeForKB(k kb.KB) string {
	if strings.TrimSpace(k.Titre) != "" && strings.TrimSpace(k.Erreur) == "" && strings.TrimSpace(k.Resolution) == "" {
		return "note"
	}
	return "incident"
}
