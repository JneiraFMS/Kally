package pages

import (
	"grz/html/elements"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// formTabs rend la bascule Édition / Aperçu des formulaires (KB, KB libre,
// journal). Les boutons portent data-preview-target="edit|preview" et leur
// état dans aria-pressed ; le script formPreviewScript bascule les panneaux
// #form-edit-pane / #form-preview-pane et rend l'aperçu via
// POST /kb/local/render.
func formTabs() gomponents.Node {
	tab := func(target, label string, pressed bool) gomponents.Node {
		return Button(
			Type("button"),
			Class("form-tab"),
			Data("preview-target", target),
			gomponents.Attr("aria-pressed", boolToStr(pressed)),
			gomponents.Attr("role", "tab"),
			gomponents.Text(label),
		)
	}
	return Div(Class("form-tabs"),
		gomponents.Attr("role", "tablist"),
		gomponents.Attr("aria-label", "Mode d'édition"),
		tab("edit", "Édition", true),
		tab("preview", "Aperçu", false),
	)
}

// formPreviewPane rend le panneau d'aperçu de l'édition : trace Erreur en
// mono (jamais du markdown) et sections markdown Notes / Résolution rendues
// par le serveur (POST /kb/local/render). Les sections sont dérivées des
// champs réellement présents (KB complète, KB libre, journal).
func formPreviewPane(champs []elements.ChampFormulaire) gomponents.Node {
	has := func(nom string) bool {
		for _, c := range champs {
			if c.Nom == nom {
				return true
			}
		}
		return false
	}

	hasErreur := has("erreur")
	hasNotes := has("notes") || has("content")
	hasResolution := has("resolution")

	nodes := []gomponents.Node{
		ID("form-preview-pane"),
		Class("form-preview-pane hidden"),
		Data("preview-pane", "preview"),
		gomponents.Attr("aria-live", "polite"),
	}

	if hasErreur {
		nodes = append(nodes, Div(Class("space-y-1.5"),
			H2(Class("text-sm font-semibold text-g-negative-text"), gomponents.Text("Erreur / Symptôme")),
			Pre(ID("preview-erreur"), Class("font-mono text-xs leading-relaxed whitespace-pre-wrap break-words text-g-hi bg-g-code border border-g-border rounded-md p-3")),
		))
	}
	if hasNotes {
		titre := "Notes & cause racine"
		if has("content") && !has("notes") {
			titre = "Note"
		}
		nodes = append(nodes, Div(Class("space-y-1.5"),
			H2(Class("text-sm font-semibold text-g-hi"), gomponents.Text(titre)),
			Div(ID("preview-notes"), Class("md preview-section")),
		))
	}
	if hasResolution {
		nodes = append(nodes, Div(Class("space-y-1.5"),
			H2(Class("text-sm font-semibold text-g-hi"), gomponents.Text("Résolution")),
			Div(ID("preview-resolution"), Class("md preview-section")),
		))
	}
	if !hasErreur && !hasNotes && !hasResolution {
		nodes = append(nodes, P(Class("preview-empty"), gomponents.Text("Rien à prévisualiser.")))
	}

	return Div(nodes...)
}

// formPreviewScript : bascule Édition / Aperçu et rendu live de l'aperçu.
// Le serveur reste seul maître du markdown (même pipeline goldmark que les
// fiches, IDs partagés résolus) via POST /kb/local/render avec le contrat
// JSON {notes, resolution} → {notesHTML, resolutionHTML}. L'Erreur est une
// trace brute : jamais envoyée au pipeline markdown.
const formPreviewScript = `/* grz-form-preview */
(function () {
"use strict";
var tabs = document.querySelectorAll("[data-preview-target]");
var editPane = document.getElementById("form-edit-pane");
var previewPane = document.getElementById("form-preview-pane");
if (!tabs.length || !editPane || !previewPane) return;

function field(name) {
	return editPane.querySelector('[name="' + name + '"]');
}

function valueOf(name) {
	var node = field(name);
	return node ? node.value : "";
}

function emptyState(node) {
	node.innerHTML = "";
	var p = document.createElement("p");
	p.className = "preview-empty";
	p.textContent = "— vide —";
	node.appendChild(p);
}

var previewSeq = 0;

function renderPreview() {
	var erreurBox = document.getElementById("preview-erreur");
	if (erreurBox) {
		var trace = valueOf("erreur");
		erreurBox.textContent = trace || "— vide —";
	}
	var notesBox = document.getElementById("preview-notes");
	var resolutionBox = document.getElementById("preview-resolution");
	if (!notesBox && !resolutionBox) return;

	var notes = valueOf("notes") || valueOf("content");
	var resolution = valueOf("resolution");
	var seq = ++previewSeq;

	fetch("/kb/local/render", {
		method: "POST",
		headers: { "Content-Type": "application/json; charset=utf-8", "Accept": "application/json" },
		body: JSON.stringify({ notes: notes, resolution: resolution })
	}).then(function (response) {
		if (!response.ok) throw new Error("render " + response.status);
		return response.json();
	}).then(function (data) {
		if (seq !== previewSeq) return;
		if (notesBox) {
			if (data.notesHTML) notesBox.innerHTML = data.notesHTML;
			else emptyState(notesBox);
		}
		if (resolutionBox) {
			if (data.resolutionHTML) resolutionBox.innerHTML = data.resolutionHTML;
			else emptyState(resolutionBox);
		}
	}).catch(function () {
		if (seq !== previewSeq) return;
		if (notesBox) { notesBox.textContent = "Aperçu indisponible (serveur de rendu injoignable)."; }
		if (resolutionBox) { resolutionBox.textContent = "Aperçu indisponible (serveur de rendu injoignable)."; }
	});
}

for (var i = 0; i < tabs.length; i++) {
	(function (tab) {
		tab.addEventListener("click", function () {
			var target = tab.getAttribute("data-preview-target") || "edit";
			for (var j = 0; j < tabs.length; j++) {
				tabs[j].setAttribute("aria-pressed", tabs[j] === tab ? "true" : "false");
			}
			var showPreview = target === "preview";
			editPane.classList.toggle("hidden", showPreview);
			previewPane.classList.toggle("hidden", !showPreview);
			if (showPreview) renderPreview();
		});
	})(tabs[i]);
}
})();`

// formPreviewScriptNode retourne le <script> de l'aperçu des formulaires.
func formPreviewScriptNode() gomponents.Node {
	return gomponents.El("script", gomponents.Raw(formPreviewScript))
}
