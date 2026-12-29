package pages

import (
	"sort"
	"strings"

	"grz/html/elements"

	"maragu.dev/gomponents"
	"maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

var navElements = []elements.NavbarElements{
	{Label: "Accueil", Href: "/"},
	{Label: "Journal", Href: "/journal"},
	{Label: "Graphe", Href: "/kb/graph"},
}

// semanticColorVars : correspondance entre les variables sémantiques
// `--color-*` (consommées par les nouveaux composants) et les tokens
// historiques `g-*` de la palette Nord. Les alias `--g-*` pointent vers ces
// variables quand elles existent, sinon portent directement l'hex.
var semanticColorVars = []struct {
	Name  string
	Token string
}{
	{"--color-background", "g-bg"},
	{"--color-surface", "g-widget"},
	{"--color-surface-elevated", "g-block"},
	{"--color-text-primary", "g-hi"},
	{"--color-text-secondary", "g-text"},
	{"--color-border", "g-border"},
	{"--color-primary", "g-accent"},
	{"--color-primary-hover", "g-cyan"},
	{"--color-success", "g-positive"},
	{"--color-warning", "g-warning"},
	{"--color-danger", "g-negative"},
	{"--color-info", "g-cyan"},
}

// semanticAliasFor : inverse de semanticColorVars (token g-* → var --color-*).
// Le premier mapping gagnant est conservé (g-cyan sert primary-hover).
func semanticAliasFor(token string) string {
	for _, m := range semanticColorVars {
		if m.Token == token {
			return m.Name
		}
	}
	return ""
}

// themeCSSRules construit les blocs `:root` (dark, par défaut) et
// `[data-theme="light"]` depuis les deux palettes : les variables
// sémantiques `--color-*` sont déclarées directement, et les tokens g-*
// historiques restent des alias (soit var(--color-*) quand un mapping
// existe, soit l'hex). La bascule claire/sombre ne change QUE ces var (la
// feuille Tailwind générée les référence, aucune hex utile en dur). Ordre
// déterministe (clés triées) pour un rendu et des tests stables.
func themeCSSRules() string {
	themes := []struct {
		selector string
		vars     ThemeVars
		scheme   string
	}{
		{selector: ":root", vars: paletteDark, scheme: "dark"},
		{selector: `[data-theme="light"]`, vars: paletteLight, scheme: "light"},
	}
	var sb strings.Builder
	for _, th := range themes {
		sb.WriteString(th.selector + "{" + "color-scheme: " + th.scheme + ";")
		for _, m := range semanticColorVars {
			sb.WriteString(m.Name + ":" + th.vars[m.Token] + ";")
		}
		names := make([]string, 0, len(th.vars))
		for name := range th.vars {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			value := th.vars[name]
			if alias := semanticAliasFor(name); alias != "" {
				value = "var(" + alias + ")"
			}
			sb.WriteString("--" + name + ":" + value + ";")
		}
		sb.WriteString("}")
	}
	return sb.String()
}

// themeInitScript : anti-FOUC — applique data-theme sur <html> AVANT le
// chargement de la feuille CSS (préférence mémorisée, sinon le préférence
// système). Marqueur grz-theme-init.
const themeInitScript = `/* grz-theme-init */
(function () {
"use strict";
var t = null;
try { t = localStorage.getItem("grz-theme"); } catch (e) {}
if (t !== "light" && t !== "dark") {
	t = (window.matchMedia && window.matchMedia("(prefers-color-scheme: light)").matches) ? "light" : "dark";
}
document.documentElement.dataset.theme = t;
})();`

// themeToggleScript : bascule clair/sombre au clic sur #theme-toggle
// (persisté en localStorage, appliqué sans rechargement grâce aux var CSS).
const themeToggleScript = `/* grz-theme-toggle */
(function () {
"use strict";
var button = document.getElementById("theme-toggle");
if (!button) return;
button.addEventListener("click", function () {
	var next = document.documentElement.dataset.theme === "light" ? "dark" : "light";
	document.documentElement.dataset.theme = next;
	try { localStorage.setItem("grz-theme", next); } catch (e) {}
});
})();`

// uiActionsScript : comportements interactifs globaux, délégués sur
// document pour fonctionner aussi sur le contenu injecté (tiroir, aperçu).
//   - copie des blocs de code markdown (.md-code-copy) et des traces
//     ([data-copy-pre]) ;
//   - copie des T-codes SAP ([data-tcode]) avec retour « Copié » ;
//   - copie du lien de la fiche ([data-copy-link]) ;
//   - confirmation en ligne de suppression ([data-delete-trigger] /
//     [data-delete-confirm] / [data-delete-cancel]) ;
//   - synchronisation du message de validation sous le champ fautif
//     (.field-error + [data-field-message-for]) ;
//   - window.grzToast(message, kind) + région #grz-toasts accessible.
const uiActionsScript = `/* ui-actions-script (inclut md-code-copy-script) */
(function () {
"use strict";

/* ---- copie presse-papiers : Clipboard API puis fallback execCommand ---- */
function fallbackCopy(text) {
	return new Promise(function (resolve, reject) {
		var textarea = document.createElement("textarea");
		textarea.value = text;
		textarea.setAttribute("readonly", "");
		textarea.style.position = "fixed";
		textarea.style.opacity = "0";
		document.body.appendChild(textarea);
		textarea.select();
		var copied = false;
		try { copied = document.execCommand("copy"); } catch (e) {}
		document.body.removeChild(textarea);
		if (copied) resolve(); else reject(new Error("copy failed"));
	});
}

function copyText(text) {
	if (navigator.clipboard && navigator.clipboard.writeText) {
		return navigator.clipboard.writeText(text).catch(function () { return fallbackCopy(text); });
	}
	return fallbackCopy(text);
}

/* ---- icônes des boutons de copie de code ---- */
var copyIcon = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="8" y="8" width="13" height="13" rx="2"></rect><path d="M16 8V5a2 2 0 0 0-2-2H5a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h3"></path></svg>';
var copiedIcon = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 4 4L19 6"></path></svg>';
var copyErrorIcon = '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"></circle><path d="m15 9-6 6m0-6 6 6"></path></svg>';

/* ---- toasts accessibles en bas à droite ---- */
function toastRegion() {
	var region = document.getElementById("grz-toasts");
	if (region) return region;
	region = document.createElement("div");
	region.id = "grz-toasts";
	region.className = "grz-toast-region";
	region.setAttribute("role", "status");
	region.setAttribute("aria-live", "polite");
	document.body.appendChild(region);
	return region;
}

function toastIcon(kind) {
	if (kind === "error") {
		return '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="12" r="9"></circle><path d="M12 7v6m0 3.5v.5"></path></svg>';
	}
	if (kind === "success") {
		return '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"></circle><path d="m8 12 3 3 5-6"></path></svg>';
	}
	return '<svg viewBox="0 0 24 24" width="16" height="16" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="12" cy="12" r="9"></circle><path d="M12 11v6m0-9.5v.5"></path></svg>';
}

window.grzToast = function (message, kind) {
	if (!message) return;
	var type = kind === "error" || kind === "success" ? kind : "info";
	var node = document.createElement("div");
	node.className = "grz-toast grz-toast-" + type;
	node.setAttribute("role", type === "error" ? "alert" : "status");
	node.innerHTML = '<span class="grz-toast-icon" aria-hidden="true">' + toastIcon(type) + '</span><span class="grz-toast-text"></span>';
	node.querySelector(".grz-toast-text").textContent = message;
	toastRegion().appendChild(node);
	window.setTimeout(function () {
		node.classList.add("leaving");
		window.setTimeout(function () { if (node.parentNode) node.parentNode.removeChild(node); }, 200);
	}, 3200);
};

/* ---- délégation de clic ---- */
document.addEventListener("click", function (event) {
	/* Blocs de code markdown : lire textContent (sans spans Chroma). */
	var codeBtn = event.target.closest ? event.target.closest(".md-code-copy") : null;
	if (codeBtn) {
		var code = codeBtn.parentElement.querySelector("pre > code");
		if (!code) return;
		codeBtn.disabled = true;
		copyText(code.textContent || "").then(function () {
			codeBtn.innerHTML = copiedIcon;
			codeBtn.setAttribute("aria-label", "Code copié dans le presse-papiers");
			window.grzToast("Code copié dans le presse-papiers", "success");
		}).catch(function () {
			codeBtn.innerHTML = copyErrorIcon;
			codeBtn.setAttribute("aria-label", "Impossible de copier le code");
			window.grzToast("Impossible de copier le code", "error");
		}).then(function () {
			codeBtn.disabled = false;
			window.setTimeout(function () {
				codeBtn.innerHTML = copyIcon + '<span class="md-code-copy-label">Copier</span>';
				codeBtn.setAttribute("aria-label", "Copier le code");
			}, 1800);
		});
		return;
	}

	/* T-code SAP : copie /nCODE, affiche Copié puis restaure. */
	var tcodeBtn = event.target.closest ? event.target.closest("[data-tcode]") : null;
	if (tcodeBtn) {
		var tcode = tcodeBtn.getAttribute("data-tcode") || "";
		if (!tcode) return;
		var label = tcodeBtn.querySelector(".tcode-chip-label");
		var original = "/n" + tcode;
		copyText(original).then(function () {
			tcodeBtn.classList.add("is-copied");
			if (label) label.textContent = "Copié";
			window.grzToast("Commande " + original + " copiée", "success");
		}).catch(function () {
			window.grzToast("Impossible de copier " + original, "error");
		}).then(function () {
			window.setTimeout(function () {
				tcodeBtn.classList.remove("is-copied");
				if (label) label.textContent = original;
			}, 1600);
		});
		return;
	}

	/* Trace d'erreur : bouton Copier à côté du <pre>. */
	var preBtn = event.target.closest ? event.target.closest("[data-copy-pre]") : null;
	if (preBtn) {
		var pre = preBtn.closest(".space-y-1\\.5, .space-y-1");
		if (pre) pre = pre.querySelector("pre");
		if (!pre) pre = preBtn.parentElement.parentElement.querySelector("pre");
		if (!pre) return;
		var oldLabel = preBtn.textContent;
		copyText(pre.textContent || "").then(function () {
			preBtn.classList.add("is-copied");
			preBtn.textContent = "Copié";
			window.grzToast("Texte copié dans le presse-papiers", "success");
		}).catch(function () {
			window.grzToast("Impossible de copier le texte", "error");
		}).then(function () {
			window.setTimeout(function () {
				preBtn.classList.remove("is-copied");
				preBtn.textContent = oldLabel;
			}, 1600);
		});
		return;
	}

	/* Copie du lien permanent de la fiche. */
	var linkBtn = event.target.closest ? event.target.closest("[data-copy-link]") : null;
	if (linkBtn) {
		var kbID = linkBtn.getAttribute("data-copy-link") || "";
		var url = linkBtn.getAttribute("data-copy-url") || (window.location.origin + "/kb/detail?id=" + encodeURIComponent(kbID));
		copyText(url).then(function () {
			window.grzToast("Lien copié dans le presse-papiers", "success");
		}).catch(function () {
			window.grzToast("Impossible de copier le lien", "error");
		});
		return;
	}

	/* Suppression : révélation de la confirmation en ligne. */
	var delTrigger = event.target.closest ? event.target.closest("[data-delete-trigger]") : null;
	if (delTrigger) {
		event.preventDefault();
		var form = delTrigger.closest("form");
		if (!form) return;
		var confirmBox = form.querySelector("[data-delete-confirm]");
		delTrigger.classList.add("hidden");
		if (confirmBox) {
			confirmBox.classList.remove("hidden");
			var confirmBtn = confirmBox.querySelector('button[type="submit"]');
			if (confirmBtn) confirmBtn.focus();
		}
		return;
	}
	var delCancel = event.target.closest ? event.target.closest("[data-delete-cancel]") : null;
	if (delCancel) {
		var form2 = delCancel.closest("form");
		if (!form2) return;
		var box = form2.querySelector("[data-delete-confirm]");
		var trig = form2.querySelector("[data-delete-trigger]");
		if (box) box.classList.add("hidden");
		if (trig) {
			trig.classList.remove("hidden");
			trig.focus();
		}
	}
});

/* ---- synchronisation des messages de validation sous le champ fautif ---- */
function messageText() {
	var zone = document.getElementById("reponse-serveur");
	if (!zone) return "";
	var message = zone.querySelector("span");
	return ((message || zone).textContent || "").trim();
}

function syncFieldErrors() {
	var fields = document.querySelectorAll(".field-error");
	for (var i = 0; i < fields.length; i++) {
		var field = fields[i];
		var msg = document.querySelector('[data-field-message-for="' + field.id + '"]');
		if (!msg) continue;
		msg.textContent = messageText();
	}
}

document.addEventListener("input", function (event) {
	var field = event.target;
	if (!field || !field.classList || !field.classList.contains("field-error")) return;
	field.classList.remove("field-error");
	var msg = document.querySelector('[data-field-message-for="' + field.id + '"]');
	if (msg) msg.textContent = "";
});

document.addEventListener("htmx:afterSwap", function () { window.setTimeout(syncFieldErrors, 0); });

var messageZone = document.getElementById("reponse-serveur");
if (messageZone && window.MutationObserver) {
	new MutationObserver(function () { window.setTimeout(syncFieldErrors, 0); })
		.observe(messageZone, { childList: true, subtree: true, characterData: true });
}
window.setTimeout(syncFieldErrors, 0);
})();`

// glanceBodyStyle : feuille inline Nodus — design system Nord (Nord Dark &
// Nord Light) : base/accessibilité, composants réutilisables (boutons,
// champs, cartes KB), rendu markdown (.md) et coloration Chroma. Toutes les
// couleurs passent par les tokens var(--g-*) définis dans palette.go ; la
// feuille des classes utilitaires, générée hors-ligne par tools/build-css,
// est servie à /assets/tailwind.css.
const glanceBodyStyle = `
/* Polices variables self-hosted (web/assets/fonts via go:embed, servies à
   /assets/fonts/) : Plus Jakarta Sans (corps) et JetBrains Mono
   (identifiants, T-codes, compteurs). font-display: swap : le texte
   s'affiche immédiatement en stack système puis bascule. */
@font-face {
	font-family: "Plus Jakarta Sans";
	src: url("/assets/fonts/plus-jakarta-sans.woff2") format("woff2");
	font-weight: 200 800;
	font-style: normal;
	font-display: swap;
}
@font-face {
	font-family: "JetBrains Mono";
	src: url("/assets/fonts/jetbrains-mono.woff2") format("woff2");
	font-weight: 100 800;
	font-style: normal;
	font-display: swap;
}

/* Variables non colorées (rayons, transitions, ombres). */
:root {
	--radius-sm: 6px;
	--radius-md: 10px;
	--radius-lg: 14px;
	--ease-settle: cubic-bezier(0.16, 1, 0.3, 1);
	--shadow-card-hover: 0 6px 20px rgba(15, 19, 26, 0.24);
	--shadow-drawer: -12px 0 36px rgba(15, 19, 26, 0.45);
}
[data-theme="light"] {
	--shadow-card-hover: 0 6px 18px rgba(46, 52, 64, 0.08);
	--shadow-drawer: -12px 0 36px rgba(46, 52, 64, 0.16);
}

/* ==========================================================================
   BASE & ACCESSIBILITÉ
   ========================================================================== */
html {
	scrollbar-gutter: stable;
	background-color: var(--g-bg);
}

body {
	margin: 0;
	background-color: var(--g-bg);
	color: var(--g-text);
	font: 14px/1.6 "Plus Jakarta Sans", ui-sans-serif, system-ui, -apple-system, sans-serif;
	-webkit-font-smoothing: antialiased;
	-moz-osx-font-smoothing: grayscale;
	transition: background-color 180ms var(--ease-settle), color 180ms var(--ease-settle);
}

::selection {
	background: color-mix(in srgb, var(--g-cyan) 30%, transparent);
	color: var(--g-hi);
}

a:focus-visible,
button:focus-visible,
input:focus-visible,
textarea:focus-visible,
select:focus-visible {
	outline: 2px solid var(--g-cyan);
	outline-offset: 2px;
}

/* Champ signalé fautif par la validation (classe posée par kb_handler) :
   contour d'erreur thémé, prioritaire sur le contour de focus clavier. */
input.field-error,
textarea.field-error,
select.field-error,
input.field-error:focus-visible,
textarea.field-error:focus-visible,
select.field-error:focus-visible {
	outline: 2px solid var(--g-negative-text);
	outline-offset: 1px;
	border-color: var(--g-negative) !important;
}

/* Loupe de la barre de recherche (command palette) : décorative, posée à
   gauche du champ — la classe .fuzzy-loupe vient avec le svg. */
.fuzzy-loupe {
	position: absolute; z-index: 1; left: 0.75rem; top: 50%;
	transform: translateY(-50%);
	color: var(--g-text); pointer-events: none;
}

/* Bouton de bascule de thème, dans la navbar : la zone cliquable vient des
   classes utilitaires, la règle ne doit pas écraser le padding. */
#theme-toggle {
	color: var(--g-text);
	cursor: pointer;
	font: inherit;
}
#theme-toggle:hover { color: var(--g-hi); }
#theme-toggle:focus-visible { outline: 2px solid var(--g-cyan); outline-offset: 2px; }
#theme-toggle .theme-icon-sun { display: none; }
#theme-toggle .theme-icon-moon { display: block; }
[data-theme="light"] #theme-toggle .theme-icon-sun { display: block; }
[data-theme="light"] #theme-toggle .theme-icon-moon { display: none; }

/* ==========================================================================
   COMPOSANTS RÉUTILISABLES (Nord Surface, Boutons, Contrôles)
   ========================================================================== */
.nord-surface {
	background-color: var(--g-widget);
	border: 1px solid var(--g-border);
	border-radius: var(--radius-md);
}

.nord-btn-primary {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	gap: 0.45rem;
	background-color: var(--g-accent);
	color: var(--g-ink);
	font-weight: 600;
	font-size: 0.8125rem;
	line-height: 1;
	padding: 0.625rem 1rem;
	border-radius: var(--radius-sm);
	border: 1px solid transparent;
	cursor: pointer;
	white-space: nowrap;
	flex-shrink: 0;
	text-decoration: none;
	transition: background-color 160ms var(--ease-settle), transform 120ms var(--ease-settle);
}
.nord-btn-primary:active:not(:disabled) { transform: translateY(1px); }
.nord-btn-primary:disabled { opacity: 0.55; cursor: not-allowed; }
.nord-btn-primary.hidden { display: none; }

.nord-btn-secondary {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	gap: 0.4rem;
	background-color: var(--g-block);
	color: var(--g-text);
	font-weight: 500;
	font-size: 0.8125rem;
	line-height: 1;
	padding: 0.5625rem 0.9rem;
	border-radius: var(--radius-sm);
	border: 1px solid var(--g-border);
	cursor: pointer;
	white-space: nowrap;
	flex-shrink: 0;
	text-decoration: none;
	transition: background-color 160ms var(--ease-settle), border-color 160ms var(--ease-settle), color 160ms var(--ease-settle);
}
.nord-btn-secondary:hover:not(:disabled) {
	border-color: var(--g-cyan);
	color: var(--g-hi);
}
.nord-btn-secondary.hidden { display: none; }

.nord-btn-danger {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	gap: 0.4rem;
	background-color: color-mix(in srgb, var(--g-negative) 15%, transparent);
	color: var(--g-negative-text);
	font-weight: 600;
	font-size: 0.8125rem;
	line-height: 1;
	padding: 0.5625rem 0.9rem;
	border-radius: var(--radius-sm);
	border: 1px solid var(--g-negative);
	cursor: pointer;
	white-space: nowrap;
	flex-shrink: 0;
	text-decoration: none;
	transition: background-color 160ms var(--ease-settle), color 160ms var(--ease-settle);
}
.nord-btn-danger:hover:not(:disabled) {
	background-color: color-mix(in srgb, var(--g-negative) 26%, transparent);
	color: var(--g-hi);
}
.nord-btn-danger:disabled { opacity: 0.55; cursor: not-allowed; }
.nord-btn-danger.hidden { display: none; }

/* Barre « Dossier local » (révélée par le script local si FSA disponible). */
.local-bar {
	display: inline-flex;
	align-items: center;
	gap: 0.5rem;
	flex-wrap: wrap;
}
.local-bar.hidden { display: none; }

/* Bouton compact de copie (trace d'erreur, etc.). */
.copy-inline-btn {
	display: inline-flex;
	align-items: center;
	gap: 0.35rem;
	padding: 0.3rem 0.55rem;
	border: 1px solid var(--g-border);
	border-radius: var(--radius-sm);
	background: var(--g-block);
	color: var(--g-text);
	font: 600 11px/1 "Plus Jakarta Sans", ui-sans-serif, system-ui, sans-serif;
	cursor: pointer;
	white-space: nowrap;
	transition: color 140ms var(--ease-settle), border-color 140ms var(--ease-settle);
}
.copy-inline-btn:hover { color: var(--g-hi); border-color: var(--g-cyan); }
.copy-inline-btn.is-copied { color: var(--g-positive-text); border-color: var(--g-positive); }

.nord-input {
	width: 100%;
	background-color: var(--g-widget);
	color: var(--g-hi);
	border: 1px solid var(--g-border);
	border-radius: var(--radius-md);
	font-size: 0.875rem;
	line-height: 1.4;
	padding: 0.5rem 0.75rem;
	transition: border-color 160ms var(--ease-settle), background-color 160ms var(--ease-settle), box-shadow 160ms var(--ease-settle);
}
.nord-input::placeholder { color: var(--g-text); }
.nord-input:hover:not(:disabled) { border-color: var(--g-accent); }
.nord-input:focus {
	outline: none;
	border-color: var(--g-cyan);
	box-shadow: 0 0 0 3px color-mix(in srgb, var(--g-accent) 20%, transparent);
}
.nord-input[readonly] {
	background-color: var(--g-block);
	color: var(--g-text);
	cursor: not-allowed;
}
/* Barre de recherche : place pour la loupe à gauche, le compteur, le bouton
   d'effacement et le raccourci « / » à droite. */
.nord-input.nord-search {
	padding: 0.625rem 7.5rem 0.625rem 2.5rem;
}
/* Le champ de recherche a son propre bouton « × » : masquer le bouton natif
   WebKit qui ferait doublon. */
.nord-search::-webkit-search-cancel-button,
.nord-search::-webkit-search-decoration {
	-webkit-appearance: none;
	appearance: none;
	display: none;
}
/* Sélecteur compact (tri de l'accueil). */
.nord-input.nord-select {
	width: auto;
	padding: 0.4rem 1.9rem 0.4rem 0.65rem;
	line-height: 1.25;
	cursor: pointer;
}
/* Le sélecteur compact peut opter pour la pleine largeur (formulaires de
   recherche) via l'utilitaire w-full : la règle composant explicite prime
   sur le width:auto compact. */
.nord-input.nord-select.w-full { width: 100%; }

/* Messages de validation sous le champ fautif (remplis par uiActionsScript). */
.field-message {
	margin: 0.25rem 0 0;
	font-size: 0.75rem;
	line-height: 1.4;
	color: var(--g-negative-text);
	font-weight: 500;
}
.field-message:empty { display: none; }

/* Onglets Édition / Aperçu des formulaires. */
.form-tabs {
	display: inline-flex;
	align-items: center;
	gap: 0.25rem;
	padding: 0.2rem;
	border: 1px solid var(--g-border);
	border-radius: var(--radius-md);
	background: var(--g-block);
}
.form-tab {
	display: inline-flex;
	align-items: center;
	gap: 0.35rem;
	padding: 0.4rem 0.75rem;
	border: 0;
	border-radius: var(--radius-sm);
	background: transparent;
	color: var(--g-text);
	font: 500 0.75rem/1 "Plus Jakarta Sans", ui-sans-serif, system-ui, sans-serif;
	cursor: pointer;
	transition: background-color 140ms var(--ease-settle), color 140ms var(--ease-settle);
}
.form-tab:hover { color: var(--g-hi); }
.form-tab[aria-pressed="true"] {
	background: var(--g-widget);
	color: var(--g-hi);
	box-shadow: 0 1px 2px rgba(15, 19, 26, 0.25);
}
.form-preview-pane.hidden { display: none; }
.preview-section { space-y: 0.5rem; }
.preview-section-title {
	font-size: 0.8125rem;
	font-weight: 600;
	color: var(--g-hi);
	margin: 0 0 0.35rem;
}
.preview-empty { color: var(--g-text); font-style: italic; font-size: 0.875rem; }

/* ==========================================================================
   CARTES KB & TIROIR LATÉRAL
   ========================================================================== */
.kb-card {
	position: relative;
	display: flex;
	flex-direction: column;
	height: 100%;
	background-color: var(--g-widget);
	border: 1px solid var(--g-border);
	border-radius: var(--radius-md);
	padding: 1.25rem;
	text-align: left;
	cursor: pointer;
	transition: border-color 170ms var(--ease-settle), box-shadow 170ms var(--ease-settle), transform 170ms var(--ease-settle), background-color 170ms var(--ease-settle);
}
.kb-card:hover {
	border-color: var(--g-cyan);
	box-shadow: var(--shadow-card-hover);
	transform: translateY(-1px);
}
.kb-card:focus-visible {
	outline: 2px solid var(--g-cyan);
	outline-offset: 2px;
}
/* Le moteur fuzzy masque les cartes par la classe .hidden : la règle
   display:flex ci-dessus ne doit jamais l'emporter. */
.kb-card.hidden { display: none; }

/* Pied de carte poussé en bas : filet fin, tag et T-code alignés. */
.kb-card-footer {
	margin-top: auto;
	padding-top: 0.75rem;
	border-top: 1px solid var(--g-border);
}

/* Masthead de l'accueil : repère vertical Frost et métriques texte nu
   (valeur mono + libellé, aucune pilule). */
.kb-masthead-bar {
	width: 3px;
	height: 1.9rem;
	flex-shrink: 0;
	border-radius: 999px;
	background: linear-gradient(180deg, var(--g-cyan), var(--g-accent));
}
.console-metrics {
	display: flex;
	flex-wrap: wrap;
	align-items: baseline;
	gap: 0.4rem 1.25rem;
	padding-top: 0.15rem;
}
.console-metric {
	display: inline-flex;
	align-items: baseline;
	gap: 0.35rem;
	white-space: nowrap;
}
.console-metric + .console-metric {
	padding-left: 1.25rem;
	border-left: 1px solid var(--g-border);
}
.console-metric-value {
	font-family: "JetBrains Mono", ui-monospace, SFMono-Regular, monospace;
	font-variant-numeric: tabular-nums;
	font-size: 0.875rem;
	font-weight: 600;
	line-height: 1.2;
	color: var(--g-hi);
}
.console-metric-label {
	font-size: 0.6875rem;
	font-weight: 500;
	letter-spacing: 0.06em;
	text-transform: uppercase;
	line-height: 1.2;
	color: var(--g-text);
}

/* Panneau « Inspection du graphe » : surface console avec filet Frost,
   compteurs en grille et encadré de lecture du nœud inspecté. */
.kg-inspection {
	position: relative;
	display: flex;
	flex-direction: column;
	gap: 1rem;
	overflow: hidden;
	padding: 1.25rem;
	background: linear-gradient(180deg, color-mix(in srgb, var(--g-cyan) 7%, var(--g-widget)), var(--g-widget) 7.5rem);
	border: 1px solid var(--g-border);
	border-radius: var(--radius-md);
}
.kg-inspection::before {
	content: "";
	position: absolute;
	inset: 0 0 auto 0;
	height: 2px;
	background: linear-gradient(90deg, var(--g-cyan), var(--g-accent) 55%, transparent);
	pointer-events: none;
}
.kg-inspection-mark {
	display: inline-flex;
	align-items: center;
	justify-content: center;
	width: 2rem;
	height: 2rem;
	flex-shrink: 0;
	border: 1px solid var(--g-border);
	border-radius: var(--radius-sm);
	background-color: var(--g-block);
	color: var(--g-cyan);
}
.kg-stats {
	display: grid;
	grid-template-columns: repeat(2, minmax(0, 1fr));
	gap: 0.5rem;
}
.kg-stat {
	display: flex;
	flex-direction: column;
	gap: 0.15rem;
	padding: 0.6rem 0.7rem;
	border: 1px solid var(--g-border);
	border-radius: var(--radius-sm);
	background-color: var(--g-block);
}
.kg-stat-value {
	font-family: "JetBrains Mono", ui-monospace, SFMono-Regular, monospace;
	font-variant-numeric: tabular-nums;
	font-size: 1rem;
	font-weight: 600;
	line-height: 1.15;
	color: var(--g-hi);
}
.kg-stat-label {
	font-size: 0.6875rem;
	font-weight: 500;
	letter-spacing: 0.06em;
	text-transform: uppercase;
	line-height: 1.2;
	color: var(--g-text);
}
.kg-readout {
	padding: 0.75rem 0.85rem;
	border: 1px solid var(--g-border);
	border-left: 2px solid var(--g-cyan);
	border-radius: var(--radius-sm);
	background-color: var(--g-block);
}
.kg-readout-label {
	margin: 0 0 0.35rem;
	font-size: 0.6875rem;
	font-weight: 600;
	letter-spacing: 0.08em;
	text-transform: uppercase;
	color: var(--g-text);
}

/* Filtres tags segmentés : l'état actif porte un fond Frost translucide et
   une bordure/texte Frost (aucune pilule). */
.tag-chip {
	display: inline-flex;
	align-items: center;
	gap: 0.25rem;
	text-decoration: none;
	cursor: pointer;
}
.tag-chip[aria-pressed="true"] {
	background-color: color-mix(in srgb, var(--g-accent) 18%, transparent);
	border-color: var(--g-accent);
	color: var(--g-accent-text);
}

/* Bascule segmentée Cartes / Tableau : actif sur la surface carte. */
.view-toggle-btn { cursor: pointer; }
.view-toggle-btn[aria-pressed="true"] {
	background-color: var(--g-widget);
	color: var(--g-hi);
	box-shadow: 0 1px 2px rgba(15, 19, 26, 0.2);
}

/* Suppression avec confirmation en ligne dans la barre d'actions. */
.delete-form {
	display: inline-flex;
	align-items: center;
	gap: 0.5rem;
	flex-wrap: wrap;
}
.delete-confirm {
	display: inline-flex;
	align-items: center;
	gap: 0.5rem;
	flex-wrap: wrap;
}
.delete-confirm.hidden { display: none; }

/* Toasts accessibles (bas droite). */
.grz-toast-region {
	position: fixed;
	right: 1.25rem;
	bottom: 1.25rem;
	z-index: 100;
	display: flex;
	flex-direction: column;
	align-items: flex-end;
	gap: 0.5rem;
	pointer-events: none;
}
.grz-toast {
	pointer-events: auto;
	display: flex;
	align-items: center;
	gap: 0.5rem;
	max-width: min(22rem, calc(100vw - 2.5rem));
	padding: 0.65rem 0.9rem;
	border: 1px solid var(--g-border);
	border-radius: var(--radius-md);
	background: var(--g-block);
	color: var(--g-text);
	font-size: 0.8125rem;
	font-weight: 500;
	box-shadow: var(--shadow-card-hover);
	animation: grz-toast-in 200ms var(--ease-settle);
}
.grz-toast.leaving { opacity: 0; transition: opacity 180ms var(--ease-settle); }
.grz-toast-icon { display: inline-flex; flex-shrink: 0; }
.grz-toast-success { border-left: 3px solid var(--g-positive); }
.grz-toast-success .grz-toast-icon { color: var(--g-positive-text); }
.grz-toast-error { border-left: 3px solid var(--g-negative); }
.grz-toast-error .grz-toast-icon { color: var(--g-negative-text); }
.grz-toast-info { border-left: 3px solid var(--g-cyan); }
.grz-toast-info .grz-toast-icon { color: var(--g-cyan); }
@keyframes grz-toast-in {
	from { opacity: 0; transform: translateY(8px); }
	to { opacity: 1; transform: translateY(0); }
}

#kb-drawer {
	transform: translateX(100%);
	transition: transform 220ms var(--ease-settle);
	box-shadow: var(--shadow-drawer);
}
#kb-drawer.open { transform: translateX(0); }
#kb-drawer-overlay {
	opacity: 0;
	pointer-events: none;
	transition: opacity 200ms var(--ease-settle);
}
#kb-drawer-overlay.open { opacity: 1; pointer-events: auto; }

/* ==========================================================================
   RENDU MARKDOWN (.md) & COLORATION CHROMA (Nord)
   ========================================================================== */
.md { overflow-wrap: anywhere; color: var(--g-text); font-size: 0.9rem; line-height: 1.65; }
.md p { margin: 0.4rem 0; }
.md ul, .md ol { margin: 0.4rem 0; padding-left: 1.35rem; }
.md ul { list-style: disc; }
.md ol { list-style: decimal; }
.md li { margin: 0.2rem 0; }
.md h1 { font-size: 1.15rem; font-weight: 600; color: var(--g-hi); margin: 0.85rem 0 0.35rem; }
.md h2 { font-size: 1.02rem; font-weight: 600; color: var(--g-hi); margin: 0.85rem 0 0.35rem; }
.md h3 { font-size: 0.92rem; font-weight: 600; color: var(--g-hi); margin: 0.85rem 0 0.35rem; }
.md code {
	font: 0.8rem "JetBrains Mono", ui-monospace, SFMono-Regular, monospace;
	color: var(--g-hi); background: var(--g-code);
	border: 1px solid color-mix(in srgb, var(--g-border) 55%, transparent);
	padding: 0.1rem 0.35rem; border-radius: 4px;
}
.md pre {
	background: var(--g-code);
	color: var(--g-hi);
	border: 1px solid var(--g-border);
	border-radius: var(--radius-sm);
	padding: 0.85rem 1rem;
	margin: 0.55rem 0;
	font: 0.78rem/1.55 "JetBrains Mono", ui-monospace, SFMono-Regular, monospace;
	/* Page détail : les longues lignes se replient, jamais de barre
	   de défilement horizontale. */
	white-space: pre-wrap;
	overflow-wrap: anywhere;
}
.md pre code { background: none; border: none; padding: 0; color: inherit; }
.md-code-block { position: relative; }
.md-code-block pre { padding-top: 2.5rem; }
.md-code-lang {
	position: absolute; z-index: 1; top: 0.55rem; left: 0.85rem;
	font: 600 10px/1 "JetBrains Mono", ui-monospace, SFMono-Regular, monospace;
	letter-spacing: 0.08em;
	text-transform: uppercase;
	color: var(--g-text);
	pointer-events: none;
}
.md-code-copy {
	position: absolute; z-index: 1; top: 0.45rem; right: 0.5rem;
	border: 1px solid var(--g-border); border-radius: 0.375rem;
	min-width: 2rem; min-height: 2rem;
	display: inline-flex; align-items: center; justify-content: center;
	gap: 0.35rem;
	padding: 0.3rem 0.55rem;
	background: var(--g-block);
	color: var(--g-text);
	font: 500 11px "Plus Jakarta Sans", ui-sans-serif, system-ui, sans-serif;
	cursor: pointer;
	transition: color 140ms var(--ease-settle), border-color 140ms var(--ease-settle);
}
.md-code-copy:hover { color: var(--g-hi); border-color: var(--g-cyan); }
.md-code-copy:focus-visible { outline: 2px solid var(--g-cyan); outline-offset: 2px; }
.md-code-copy:disabled { cursor: wait; opacity: 0.7; }

/* T-codes cliquables (copie /nCODE) : retour Copié en Aurora Green
   accessible (g-positive-text). */
.tcode-chip {
	display: inline-flex;
	align-items: center;
	padding: 0.2rem 0.5rem;
	border: 1px solid var(--g-border);
	border-radius: var(--radius-sm);
	background: var(--g-code);
	color: var(--g-accent-text);
	font: 500 11px/1.4 "JetBrains Mono", ui-monospace, SFMono-Regular, monospace;
	cursor: pointer;
	transition: border-color 140ms var(--ease-settle), color 140ms var(--ease-settle);
}
.tcode-chip:hover { border-color: var(--g-cyan); color: var(--g-hi); }
.tcode-chip.is-copied {
	color: var(--g-positive-text);
	border-color: var(--g-positive);
	background: color-mix(in srgb, var(--g-positive) 12%, var(--g-code));
}
/* Surlignage des termes dans les résultats de recherche plein texte
   (journal et KB) : fond discret dérivé du warning, le texte conserve son
   contraste. */
.search-mark {
	background: color-mix(in srgb, var(--g-warning) 30%, transparent);
	color: inherit;
	border-radius: 2px;
	padding: 0 1px;
}
.md a { color: var(--g-accent-text); text-decoration: underline; text-underline-offset: 2px; }
.md a:hover { color: var(--g-hi); }
.md img {
	max-width: 100%;
	height: auto;
	border-radius: var(--radius-sm);
	margin: 0.5rem 0;
}
.md a.wikilink { text-underline-offset: 2px; }
.md a.wikilink-missing {
	color: var(--g-negative-text);
	text-decoration-style: dashed;
}
.md blockquote {
	margin: 0.5rem 0;
	padding: 0.5rem 0.9rem;
	background-color: var(--g-block);
	border: 1px solid var(--g-border);
	border-radius: var(--radius-sm);
	color: var(--g-text);
}
.md table {
	display: block;
	max-width: 100%;
	overflow-x: auto;
	border-collapse: collapse;
	margin: 0.65rem 0;
	border: 1px solid var(--g-border);
	border-radius: var(--radius-sm);
}
.md th, .md td {
	text-align: left;
	border-bottom: 1px solid var(--g-border);
	padding: 0.45rem 0.75rem;
	font-size: 0.82rem;
}
.md tr:last-child td { border-bottom: none; }
.md th {
	background: var(--g-block);
	color: var(--g-hi);
	font-weight: 600;
}

/* Coloration syntaxique (Chroma, mode classes) : familles token couvertes,
   le reste hérite de la couleur du texte. Tokens g-syn-* calibrés pour
   >= 4.5:1 sur g-code. */
.chroma-k, .chroma-kd, .chroma-kn, .chroma-kp, .chroma-kr, .chroma-kv,
.chroma-kt, .chroma-ow, .chroma-kc { color: var(--g-syn-keyword); font-weight: 600; }
.chroma-s, .chroma-s1, .chroma-s2, .chroma-sd, .chroma-se, .chroma-si,
.chroma-sx, .chroma-ss, .chroma-sa { color: var(--g-syn-string); }
.chroma-m, .chroma-mi, .chroma-mf, .chroma-mh, .chroma-mb, .chroma-mx,
.chroma-mo, .chroma-il { color: var(--g-syn-number); }
.chroma-c, .chroma-c1, .chroma-ch, .chroma-cm, .chroma-cs, .chroma-cp,
.chroma-cd { color: var(--g-syn-comment); font-style: italic; }
.chroma-nf, .chroma-fm, .chroma-na { color: var(--g-syn-fn); font-weight: 600; }
.chroma-nc, .chroma-nb, .chroma-no, .chroma-nn { color: var(--g-syn-type); font-weight: 600; }
.chroma-nv, .chroma-o { color: var(--g-hi); }
.chroma-err, .chroma-w { color: var(--g-syn-error); }

/* Respect strict des préférences d'accessibilité */
@media (prefers-reduced-motion: reduce) {
	*, *::before, *::after {
		transition-duration: 0.01ms !important;
		animation-duration: 0.01ms !important;
	}
}
`

// toastRegion rend la région vide des toasts accessibles (bas droite) ;
// window.grzToast y insère les notifications (succès, info, erreur).
func toastRegion() gomponents.Node {
	return Div(
		ID("grz-toasts"),
		Class("grz-toast-region"),
		gomponents.Attr("role", "status"),
		gomponents.Attr("aria-live", "polite"),
	)
}

// layout assemble la structure HTML commune (head, scripts, navbar)
// avec le thème Nodus commutable (Nord dark par défaut, Nord light).
func layout(title string, currentPath string, content []gomponents.Node) gomponents.Node {
	return components.HTML5(components.HTML5Props{
		Title:    title,
		Language: "fr",
		Head: []gomponents.Node{
			// Anti-FOUC : data-theme posé AVANT le chargement de la feuille
			gomponents.El("script", gomponents.Raw(themeInitScript)),
			// Feuille locale générée hors-ligne (tools/build-css.sh) :
			// classes utilitaires + preflight, tokens g-* = var(--g-*)
			Link(Rel("stylesheet"), Href("/assets/tailwind.css")),
			// Règles de thème (:root dark + [data-theme=light]) + base + composants + .md
			gomponents.El("style", gomponents.Raw(themeCSSRules()+glanceBodyStyle)),
			Script(Src("https://unpkg.com/htmx.org@1.9.10")), // Pour soumettre sans recharger
		},
		Body: []gomponents.Node{
			elements.NavbarCustom(navElements, currentPath,
				elements.NavbarPrimary{Label: "Créer une KB", Href: "/kb/new"}),
			// Bascule clair/sombre (script câblé après la navbar)
			gomponents.El("script", gomponents.Raw(themeToggleScript)),
			gomponents.Group(content),
			// Région des toasts accessibles + comportements interactifs
			// globaux (copie, confirmation en ligne, messages de champ).
			toastRegion(),
			gomponents.El("script", gomponents.Raw(uiActionsScript)),
		},
	})
}
