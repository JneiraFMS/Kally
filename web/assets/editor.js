/* ==========================================================================
   Nodus — Éditeur unifié : bascule Incident SAP / Note libre, onglets
   Édition / Aperçu et rendu Markdown sécurisé via POST /kb/local/render.
   L'Erreur reste une trace brute (textContent, jamais Markdown).
   ========================================================================== */

function el(tag, className, text) {
	const node = document.createElement(tag);
	if (className) node.className = className;
	if (text !== undefined && text !== null) node.textContent = text;
	return node;
}

function setEmpty(node) {
	node.replaceChildren();
	node.appendChild(el("p", "preview-empty", "— vide —"));
}

export function initEditor() {
	const editPane = document.getElementById("form-edit-pane");
	const previewPane = document.getElementById("form-preview-pane");
	const previewTabs = Array.prototype.slice.call(document.querySelectorAll("[data-preview-target]"));
	if (!editPane || !previewPane || !previewTabs.length) return;

	const editorForm = document.querySelector("[data-editor-form]");
	const modeButtons = Array.prototype.slice.call(document.querySelectorAll("[data-editor-mode]"));
	const modeInput = editorForm ? editorForm.querySelector("[data-editor-mode-input]") : null;
	let previewSeq = 0;
	let debounceTimer = null;

	function field(name) {
		return editPane.querySelector('[name="' + name + '"]');
	}

	function valueOf(name) {
		const node = field(name);
		if (!node || node.disabled) return "";
		return node.value || "";
	}

	function isPreviewVisible() {
		return !previewPane.hidden;
	}

	function renderPreview() {
		const erreurBox = document.getElementById("preview-erreur");
		if (erreurBox) {
			const trace = valueOf("erreur");
			erreurBox.textContent = trace || "— vide —";
		}
		const titreEl = document.getElementById("preview-titre");
		if (titreEl) {
			const titre = valueOf("titre").trim();
			titreEl.textContent = titre;
			titreEl.hidden = titre === "";
		}
		const notesBox = document.getElementById("preview-notes");
		const resolutionBox = document.getElementById("preview-resolution");
		if (!notesBox && !resolutionBox) return;

		const notes = valueOf("notes") || valueOf("content");
		const resolution = valueOf("resolution");
		const seq = ++previewSeq;

		if (!notes.trim() && !resolution.trim()) {
			if (notesBox) setEmpty(notesBox);
			if (resolutionBox) setEmpty(resolutionBox);
			return;
		}

		fetch("/kb/local/render", {
			method: "POST",
			headers: { "Content-Type": "application/json; charset=utf-8", Accept: "application/json" },
			body: JSON.stringify({ notes: notes, resolution: resolution }),
		}).then(function (response) {
			if (!response.ok) throw new Error("render " + response.status);
			return response.json();
		}).then(function (data) {
			if (seq !== previewSeq) return;
			if (notesBox) {
				if (data.notesHTML) notesBox.innerHTML = data.notesHTML;
				else setEmpty(notesBox);
			}
			if (resolutionBox) {
				if (data.resolutionHTML) resolutionBox.innerHTML = data.resolutionHTML;
				else setEmpty(resolutionBox);
			}
		}).catch(function () {
			if (seq !== previewSeq) return;
			const message = "Aperçu indisponible (serveur de rendu injoignable).";
			if (notesBox) notesBox.textContent = message;
			if (resolutionBox) resolutionBox.textContent = message;
		});
	}

	function showPane(target) {
		const showPreview = target === "preview";
		editPane.hidden = showPreview;
		previewPane.hidden = !showPreview;
		previewTabs.forEach(function (tab) {
			const pressed = tab.getAttribute("data-preview-target") === target;
			tab.setAttribute("aria-pressed", pressed ? "true" : "false");
			tab.setAttribute("aria-selected", pressed ? "true" : "false");
		});
		if (showPreview) renderPreview();
	}

	previewTabs.forEach(function (tab) {
		tab.addEventListener("click", function () {
			showPane(tab.getAttribute("data-preview-target") === "preview" ? "preview" : "edit");
		});
	});

	editPane.addEventListener("input", function () {
		if (!isPreviewVisible()) return;
		window.clearTimeout(debounceTimer);
		debounceTimer = window.setTimeout(renderPreview, 260);
	});

	/* ---- Bascule Incident SAP / Note libre ---- */
	function applyMode(mode) {
		if (!editorForm) return;
		if (mode !== "note") mode = "incident";
		editorForm.setAttribute("data-mode", mode);
		if (modeInput) modeInput.value = mode;
		modeButtons.forEach(function (button) {
			const pressed = button.getAttribute("data-editor-mode") === mode;
			button.setAttribute("aria-pressed", pressed ? "true" : "false");
		});
		Array.prototype.slice.call(editorForm.querySelectorAll("[data-mode-field]")).forEach(function (wrapper) {
			const scope = wrapper.getAttribute("data-mode-field");
			const hide = (scope === "incident" && mode === "note") || (scope === "note" && mode === "incident");
			wrapper.hidden = hide;
			Array.prototype.slice.call(wrapper.querySelectorAll("input, textarea, select")).forEach(function (control) {
				control.disabled = hide;
			});
		});
		if (isPreviewVisible()) renderPreview();
	}

	if (editorForm && modeButtons.length) {
		modeButtons.forEach(function (button) {
			button.addEventListener("click", function () {
				applyMode(button.getAttribute("data-editor-mode"));
			});
		});
		applyMode(editorForm.getAttribute("data-mode") || "incident");
	}

	// Si un onglet Aperçu est déjà actif au chargement (historique), on rend.
	if (isPreviewVisible()) renderPreview();
}

export default { initEditor };
