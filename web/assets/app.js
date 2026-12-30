/* ==========================================================================
   Nodus — module principal (ES module, aucune dépendance externe)
   Thème, navigation mobile, palette ⌘K, toasts, copie presse-papiers,
   confirmation inline, messages de champ, collage d'images, bibliothèque
   locale (File System Access) et initialisation des modules de vue.
   ========================================================================== */
/* Confirmation inline de suppression : aucun dialogue navigateur bloquant. */

const prefersReducedMotion = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
void prefersReducedMotion;

/* --------------------------------------------------------------------------
   Utilitaires DOM
   -------------------------------------------------------------------------- */
function el(tag, className, text) {
	const node = document.createElement(tag);
	if (className) node.className = className;
	if (text !== undefined && text !== null) node.textContent = text;
	return node;
}

function qs(selector, root) {
	return (root || document).querySelector(selector);
}

function qsa(selector, root) {
	return Array.prototype.slice.call((root || document).querySelectorAll(selector));
}

function isEditable(target) {
	if (!target) return false;
	const tag = target.tagName;
	return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || target.isContentEditable === true;
}

/* --------------------------------------------------------------------------
   Toasts accessibles (role=status / aria-live=polite)
   -------------------------------------------------------------------------- */
const TOAST_ICONS = {
	success: "M5 12l4 4L19 6",
	error: "M6 6l12 12M18 6L6 18",
	info: "M12 8v.5M12 11v5",
};

function toastIcon(kind) {
	const svg = document.createElementNS("http://www.w3.org/2000/svg", "svg");
	svg.setAttribute("viewBox", "0 0 24 24");
	svg.setAttribute("width", "16");
	svg.setAttribute("height", "16");
	svg.setAttribute("aria-hidden", "true");
	svg.setAttribute("fill", "none");
	svg.setAttribute("stroke", "currentColor");
	svg.setAttribute("stroke-width", "2");
	svg.setAttribute("stroke-linecap", "round");
	svg.setAttribute("stroke-linejoin", "round");
	if (kind === "info") {
		const c = document.createElementNS("http://www.w3.org/2000/svg", "circle");
		c.setAttribute("cx", "12");
		c.setAttribute("cy", "12");
		c.setAttribute("r", "9");
		svg.appendChild(c);
	}
	const p = document.createElementNS("http://www.w3.org/2000/svg", "path");
	p.setAttribute("d", TOAST_ICONS[kind] || TOAST_ICONS.info);
	svg.appendChild(p);
	return svg;
}

function toastRegion() {
	let region = document.getElementById("grz-toasts");
	if (region) return region;
	region = el("div", "toast-region");
	region.id = "grz-toasts";
	region.setAttribute("role", "status");
	region.setAttribute("aria-live", "polite");
	document.body.appendChild(region);
	return region;
}

export function toast(message, kind) {
	if (!message) return;
	const type = kind === "error" || kind === "success" ? kind : "info";
	const node = el("div", "toast toast-" + type);
	node.setAttribute("role", type === "error" ? "alert" : "status");
	const icon = el("span", "toast-icon");
	icon.setAttribute("aria-hidden", "true");
	icon.appendChild(toastIcon(type));
	const text = el("span", "toast-text", message);
	node.appendChild(icon);
	node.appendChild(text);
	toastRegion().appendChild(node);
	window.setTimeout(function () {
		node.classList.add("leaving");
		window.setTimeout(function () {
			if (node.parentNode) node.parentNode.removeChild(node);
		}, 180);
	}, 3200);
}

window.grzToast = toast;
window.nodusToast = toast;

/* --------------------------------------------------------------------------
   Presse-papiers sécurisé (Clipboard API puis repli execCommand)
   -------------------------------------------------------------------------- */
function fallbackCopy(text) {
	return new Promise(function (resolve, reject) {
		const textarea = document.createElement("textarea");
		textarea.value = text;
		textarea.setAttribute("readonly", "");
		textarea.style.position = "fixed";
		textarea.style.opacity = "0";
		document.body.appendChild(textarea);
		textarea.select();
		let copied = false;
		try {
			copied = document.execCommand("copy");
		} catch (error) {
			toast("Impossible de copier dans le presse-papiers", "error");
		}
		document.body.removeChild(textarea);
		if (copied) resolve();
		else reject(new Error("copy failed"));
	});
}

export function copyText(text) {
	if (navigator.clipboard && navigator.clipboard.writeText) {
		return navigator.clipboard.writeText(text).catch(function () {
			return fallbackCopy(text);
		});
	}
	return fallbackCopy(text);
}

window.nodusCopy = copyText;

/* --------------------------------------------------------------------------
   Thème (Polar Night sombre par défaut / Snow Storm clair)
   -------------------------------------------------------------------------- */
function currentTheme() {
	return document.documentElement.dataset.theme === "light" ? "light" : "dark";
}

function syncThemeControls() {
	const theme = currentTheme();
	const name = theme === "dark" ? "Snow Storm" : "Polar Night";
	const mode = theme === "dark" ? "Clair" : "Sombre";
	qsa("[data-theme-name]").forEach(function (node) {
		node.textContent = name;
	});
	qsa("[data-theme-mode]").forEach(function (node) {
		node.textContent = mode;
	});
	qsa("[data-theme-toggle]").forEach(function (button) {
		button.setAttribute("aria-label", "Basculer le thème — " + name + " (" + mode + ")");
	});
}

export function setTheme(next) {
	const theme = next === "light" ? "light" : "dark";
	document.documentElement.dataset.theme = theme;
	try {
		localStorage.setItem("grz-theme", theme);
	} catch (error) {
		void error;
	}
	syncThemeControls();
}

function toggleTheme() {
	setTheme(currentTheme() === "light" ? "dark" : "light");
}
window.nodusToggleTheme = toggleTheme;

/* --------------------------------------------------------------------------
   Navigation mobile (sidebar en tiroir < 1024 px)
   -------------------------------------------------------------------------- */
function initSidebarDrawer() {
	const sidebar = document.getElementById("sidebar");
	const overlay = qs("[data-sidebar-overlay]");
	const toggles = qsa("[data-sidebar-toggle]");
	if (!sidebar || !overlay) return;

	function setOpen(open) {
		sidebar.classList.toggle("open", open);
		overlay.classList.toggle("open", open);
		if (open) sidebar.removeAttribute("inert");
		else sidebar.setAttribute("inert", "");
		toggles.forEach(function (toggle) {
			toggle.setAttribute("aria-expanded", open ? "true" : "false");
			toggle.setAttribute("aria-label", open ? "Fermer la navigation" : "Ouvrir la navigation");
		});
		if (!open) {
			syncSidebarInert();
		}
	}

	function syncSidebarInert() {
		// En desktop la sidebar n'est jamais inerte ; en mobile fermée elle
		// est retirée de l'ordre de tabulation.
		const mobile = window.matchMedia("(max-width: 1023px)").matches;
		if (mobile && !sidebar.classList.contains("open")) sidebar.setAttribute("inert", "");
		else sidebar.removeAttribute("inert");
	}

	toggles.forEach(function (toggle) {
		toggle.addEventListener("click", function () {
			setOpen(!sidebar.classList.contains("open"));
		});
	});
	overlay.addEventListener("click", function () {
		setOpen(false);
	});
	sidebar.addEventListener("click", function (event) {
		const link = event.target.closest ? event.target.closest("a") : null;
		if (link && window.matchMedia("(max-width: 1023px)").matches) setOpen(false);
	});
	document.addEventListener("keydown", function (event) {
		if (event.key === "Escape" && sidebar.classList.contains("open")) setOpen(false);
	});
	window.addEventListener("resize", syncSidebarInert);
	syncSidebarInert();
}

/* --------------------------------------------------------------------------
   Tiroir KB (drawer) : fragment /kb/panel injecté sans rechargement
   -------------------------------------------------------------------------- */
function initDrawer() {
	const drawer = document.getElementById("kb-drawer");
	const body = document.getElementById("kb-drawer-body");
	const overlay = qs("[data-drawer-overlay]");
	const closeBtn = document.getElementById("kb-drawer-close");
	if (!drawer || !body || !overlay || !closeBtn) return null;

	let lastTrigger = null;
	let currentId = "";

	function openDrawer(trigger) {
		lastTrigger = trigger || document.activeElement;
		overlay.classList.add("open");
		overlay.setAttribute("aria-hidden", "false");
		drawer.classList.add("open");
		drawer.setAttribute("aria-hidden", "false");
		document.body.style.overflow = "hidden";
		closeBtn.focus();
	}

	function closeDrawer() {
		if (!drawer.classList.contains("open")) return;
		overlay.classList.remove("open");
		overlay.setAttribute("aria-hidden", "true");
		drawer.classList.remove("open");
		drawer.setAttribute("aria-hidden", "true");
		document.body.style.overflow = "";
		currentId = "";
		if (lastTrigger && typeof lastTrigger.focus === "function") lastTrigger.focus();
		lastTrigger = null;
		window.setTimeout(function () {
			if (!drawer.classList.contains("open")) body.replaceChildren();
		}, 200);
	}

	function setDrawerHeading(id, moduleLabel) {
		const idEl = document.getElementById("kb-drawer-id");
		const moduleEl = document.getElementById("kb-drawer-module");
		if (idEl) idEl.textContent = id || "";
		if (moduleEl) moduleEl.textContent = moduleLabel || "";
	}

	function loadPanel(id, trigger) {
		currentId = id;
		return fetch("/kb/panel?id=" + encodeURIComponent(id), { headers: { Accept: "text/html" } })
			.then(function (response) {
				if (!response.ok) throw new Error("status " + response.status);
				return response.text();
			})
			.then(function (html) {
				if (currentId !== id) return;
				body.replaceChildren();
				body.insertAdjacentHTML("afterbegin", html);
				const panel = body.querySelector("#kb-panel");
				setDrawerHeading(
					(panel && panel.getAttribute("data-kb-id")) || id,
					(panel && panel.getAttribute("data-kb-module")) || ""
				);
				body.scrollTop = 0;
				openDrawer(trigger);
				document.dispatchEvent(new CustomEvent("nodus:panel-loaded", { detail: { id: id, host: body } }));
			});
	}

	function openDrawerWithHTML(id, html, trigger, moduleLabel) {
		body.replaceChildren();
		body.insertAdjacentHTML("afterbegin", html);
		setDrawerHeading(id, moduleLabel || "");
		body.scrollTop = 0;
		openDrawer(trigger);
		document.dispatchEvent(new CustomEvent("nodus:panel-loaded", { detail: { id: id, host: body } }));
	}

	function openDrawerWithNode(id, node, trigger, moduleLabel) {
		body.replaceChildren();
		if (node) body.appendChild(node);
		setDrawerHeading(id, moduleLabel || "");
		body.scrollTop = 0;
		openDrawer(trigger);
		document.dispatchEvent(new CustomEvent("nodus:panel-loaded", { detail: { id: id, host: body } }));
	}

	overlay.addEventListener("click", closeDrawer);
	closeBtn.addEventListener("click", closeDrawer);
	document.addEventListener("keydown", function (event) {
		if (event.key === "Escape" && drawer.classList.contains("open")) closeDrawer();
	});
	// Navigation interne au tiroir : les liens vers une fiche rechargent le
	// fragment dans le tiroir (sauf clic modifié).
	drawer.addEventListener("click", function (event) {
		const link = event.target.closest ? event.target.closest('a[href^="/kb/detail?id="]') : null;
		if (!link || !body.contains(link)) return;
		if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) return;
		event.preventDefault();
		const href = link.getAttribute("href") || "";
		const nextId = decodeURIComponent(href.replace("/kb/detail?id=", ""));
		if (!nextId) return;
		if (window.nodusOpenLocalEntry && document.querySelector('[data-local-entry][data-kb-open="' + cssEscape(nextId) + '"]')) {
			window.nodusOpenLocalEntry(nextId, { mode: "drawer", trigger: lastTrigger });
			return;
		}
		loadPanel(nextId, lastTrigger).catch(function () {
			window.location.href = href;
		});
	});

	function cssEscape(value) {
		if (window.CSS && window.CSS.escape) return window.CSS.escape(value);
		return String(value).replace(/["\\]/g, "\\$&");
	}

	return {
		openId: function (id, trigger) {
			loadPanel(id, trigger).catch(function () {
				window.location.href = "/kb/detail?id=" + encodeURIComponent(id);
			});
		},
		openHTML: openDrawerWithHTML,
		openNode: openDrawerWithNode,
		close: closeDrawer,
		isOpen: function () {
			return drawer.classList.contains("open");
		},
		body: body,
	};
}

const drawerApi = initDrawer();
window.nodusDrawer = drawerApi;

/* --------------------------------------------------------------------------
   Confirmation inline de suppression (sans dialogue navigateur)
   -------------------------------------------------------------------------- */
function initDeleteConfirm() {
	document.addEventListener("click", function (event) {
		const trigger = event.target.closest ? event.target.closest("[data-delete-trigger]") : null;
		if (trigger) {
			event.preventDefault();
			const form = trigger.closest("form");
			if (!form) return;
			const confirmBox = form.querySelector("[data-delete-confirm]");
			trigger.hidden = true;
			if (confirmBox) {
				confirmBox.hidden = false;
				const submit = confirmBox.querySelector('button[type="submit"]');
				if (submit) submit.focus();
			}
			return;
		}
		const cancel = event.target.closest ? event.target.closest("[data-delete-cancel]") : null;
		if (cancel) {
			event.preventDefault();
			const form = cancel.closest("form");
			if (!form) return;
			const box = form.querySelector("[data-delete-confirm]");
			const trig = form.querySelector("[data-delete-trigger]");
			if (box) box.hidden = true;
			if (trig) {
				trig.hidden = false;
				trig.focus();
			}
		}
	});
}

/* --------------------------------------------------------------------------
   Copie presse-papiers déléguée (code, cible, T-code, lien, wikilink, cheat)
   -------------------------------------------------------------------------- */
function flashCopied(button, labelNode, original, duration) {
	button.classList.add("is-copied");
	if (labelNode) labelNode.textContent = "Copié";
	window.setTimeout(function () {
		button.classList.remove("is-copied");
		if (labelNode) labelNode.textContent = original;
	}, duration || 1600);
}

function initCopyDelegation() {
	document.addEventListener("click", function (event) {
		if (!event.target.closest) return;

		const codeBlockBtn = event.target.closest(".md-code-copy");
		if (codeBlockBtn) {
			const block = codeBlockBtn.closest(".md-code-block");
			const code = block ? block.querySelector("pre > code") : null;
			if (!code) return;
			const label = codeBlockBtn.querySelector(".md-code-copy-label");
			copyText(code.textContent || "").then(function () {
				toast("Code copié dans le presse-papiers", "success");
				if (label) {
					flashCopied(codeBlockBtn, label, "Copier", 1800);
				} else {
					codeBlockBtn.classList.add("is-copied");
					window.setTimeout(function () {
						codeBlockBtn.classList.remove("is-copied");
					}, 1600);
				}
			}).catch(function () {
				toast("Impossible de copier le code", "error");
			});
			return;
		}

		const codeBtn = event.target.closest("[data-copy-code]");
		if (codeBtn) {
			const code = codeBtn.getAttribute("data-copy-code") || "";
			if (!code) return;
			copyText(code).then(function () {
				toast(code + " copié dans le presse-papiers", "success");
				const original = codeBtn.textContent;
				flashCopied(codeBtn, codeBtn, original, 1400);
			}).catch(function () {
				toast("Impossible de copier " + code, "error");
			});
			return;
		}

		const targetBtn = event.target.closest("[data-copy-target]");
		if (targetBtn) {
			const selector = targetBtn.getAttribute("data-copy-target");
			const target = selector ? document.querySelector(selector) : null;
			if (!target) return;
			copyText(target.textContent || "").then(function () {
				toast(targetBtn.getAttribute("data-copy-toast") || "Copié dans le presse-papiers", "success");
				const original = targetBtn.textContent;
				flashCopied(targetBtn, targetBtn, original, 1500);
			}).catch(function () {
				toast("Impossible de copier le contenu", "error");
			});
			return;
		}

		const preBtn = event.target.closest("[data-copy-pre]");
		if (preBtn) {
			const host = preBtn.closest(".reader-section, .form-section, .space-y-1\\.5, .space-y-1") || preBtn.parentElement;
			const pre = host ? host.querySelector("pre") : null;
			if (!pre) return;
			copyText(pre.textContent || "").then(function () {
				toast("Texte copié dans le presse-papiers", "success");
				const original = preBtn.textContent;
				flashCopied(preBtn, preBtn, original, 1500);
			}).catch(function () {
				toast("Impossible de copier le texte", "error");
			});
			return;
		}

		const tcodeBtn = event.target.closest("[data-tcode]");
		if (tcodeBtn) {
			const tcode = tcodeBtn.getAttribute("data-tcode") || "";
			if (!tcode) return;
			const original = tcode;
			const label = tcodeBtn.querySelector(".tcode-chip-label");
			copyText(original).then(function () {
				toast("T-code " + original + " copié", "success");
				flashCopied(tcodeBtn, label, original, 1500);
			}).catch(function () {
				toast("Impossible de copier " + original, "error");
			});
			return;
		}

		const wikiBtn = event.target.closest("[data-copy-wikilink]");
		if (wikiBtn) {
			const wiki = wikiBtn.getAttribute("data-copy-wikilink") || "";
			if (!wiki) return;
			copyText(wiki).then(function () {
				toast("Wikilink " + wiki + " copié", "success");
			}).catch(function () {
				toast("Impossible de copier le wikilink", "error");
			});
			return;
		}

		const linkBtn = event.target.closest("[data-copy-link]");
		if (linkBtn) {
			const id = linkBtn.getAttribute("data-copy-link") || "";
			const url = linkBtn.getAttribute("data-copy-url") ||
				(window.location.origin + "/kb/detail?id=" + encodeURIComponent(id));
			copyText(url).then(function () {
				toast("Lien copié dans le presse-papiers", "success");
			}).catch(function () {
				toast("Impossible de copier le lien", "error");
			});
		}
	});
}

/* --------------------------------------------------------------------------
   Messages de validation sous le champ fautif
   -------------------------------------------------------------------------- */
function initFieldMessages() {
	function messageText() {
		const zone = document.getElementById("reponse-serveur");
		if (!zone) return "";
		return (zone.textContent || "").trim();
	}

	function sync() {
		qsa(".field-error").forEach(function (field) {
			const msg = document.querySelector('[data-field-message-for="' + field.id + '"]');
			if (msg) msg.textContent = messageText();
		});
	}

	document.addEventListener("input", function (event) {
		const field = event.target;
		if (!field || !field.classList || !field.classList.contains("field-error")) return;
		field.classList.remove("field-error");
		const msg = document.querySelector('[data-field-message-for="' + field.id + '"]');
		if (msg) msg.textContent = "";
	});

	const zone = document.getElementById("reponse-serveur");
	if (zone && window.MutationObserver) {
		new MutationObserver(function () {
			window.setTimeout(sync, 0);
		}).observe(zone, { childList: true, subtree: true, characterData: true });
	}
	window.setTimeout(sync, 0);
	window.nodusSyncFieldMessages = sync;
}

/* --------------------------------------------------------------------------
   Collage / glisser-déposer d'images dans les zones Markdown
   -------------------------------------------------------------------------- */
function initImagePaste() {
	const MAX_SIZE = 5 * 1024 * 1024;
	let counter = 0;

	function insertAt(textarea, text) {
		const start = textarea.selectionStart;
		const end = textarea.selectionEnd;
		const value = textarea.value;
		textarea.value = value.slice(0, start) + text + value.slice(end);
		textarea.selectionStart = textarea.selectionEnd = start + text.length;
		textarea.dispatchEvent(new Event("input", { bubbles: true }));
	}

	function setBusy(textarea, busy) {
		const form = textarea.form;
		if (!form) return;
		qsa('button[type="submit"]', form).forEach(function (button) {
			button.disabled = busy;
		});
	}

	function upload(textarea, file) {
		if (!file || file.type.indexOf("image/") !== 0) return Promise.resolve();
		if (file.size > MAX_SIZE) {
			toast("Image trop volumineuse (5 Mo maximum)", "error");
			return Promise.resolve();
		}
		counter += 1;
		const marker = "![envoi de l'image " + counter + "…]()";
		insertAt(textarea, marker);
		setBusy(textarea, true);
		return fetch("/media", {
			method: "POST",
			headers: { "Content-Type": file.type },
			body: file,
		}).then(function (response) {
			if (!response.ok) {
				return response.json().catch(function () {
					return {};
				}).then(function (data) {
					throw new Error((data && data.error) || "Envoi de l'image impossible");
				});
			}
			return response.json();
		}).then(function (data) {
			textarea.value = textarea.value.replace(marker, "![image](" + data.url + ")");
			textarea.dispatchEvent(new Event("input", { bubbles: true }));
		}).catch(function (error) {
			textarea.value = textarea.value.replace(marker, "");
			textarea.dispatchEvent(new Event("input", { bubbles: true }));
			toast(error.message || "Envoi de l'image impossible", "error");
		}).then(function () {
			setBusy(textarea, false);
		});
	}

	function uploadAll(textarea, files) {
		const images = Array.prototype.slice.call(files).filter(function (file) {
			return file && file.type && file.type.indexOf("image/") === 0;
		});
		return images.reduce(function (chain, file) {
			return chain.then(function () {
				return upload(textarea, file);
			});
		}, Promise.resolve());
	}

	function hasFiles(dataTransfer) {
		if (!dataTransfer || !dataTransfer.types) return false;
		return Array.prototype.indexOf.call(dataTransfer.types, "Files") !== -1;
	}

	function bind(textarea) {
		if (textarea.dataset.imagePasteBound === "1") return;
		textarea.dataset.imagePasteBound = "1";
		textarea.addEventListener("paste", function (event) {
			const data = event.clipboardData;
			if (!data || !data.items) return;
			const files = [];
			for (let i = 0; i < data.items.length; i++) {
				if (data.items[i].kind === "file") {
					const file = data.items[i].getAsFile();
					if (file && file.type.indexOf("image/") === 0) files.push(file);
				}
			}
			if (!files.length) return;
			event.preventDefault();
			uploadAll(textarea, files);
		});
		textarea.addEventListener("dragover", function (event) {
			if (!hasFiles(event.dataTransfer)) return;
			event.preventDefault();
			event.dataTransfer.dropEffect = "copy";
			textarea.classList.add("is-dragover");
		});
		textarea.addEventListener("dragleave", function () {
			textarea.classList.remove("is-dragover");
		});
		textarea.addEventListener("drop", function (event) {
			textarea.classList.remove("is-dragover");
			if (!event.dataTransfer || !event.dataTransfer.files || !event.dataTransfer.files.length) return;
			if (!hasFiles(event.dataTransfer)) return;
			event.preventDefault();
			uploadAll(textarea, event.dataTransfer.files);
		});
	}

	qsa("textarea[data-image-paste]").forEach(bind);
	window.nodusBindImagePaste = function (root) {
		qsa("textarea[data-image-paste]", root || document).forEach(bind);
	};
}

/* --------------------------------------------------------------------------
   Palette de commandes (⌘K / Ctrl+K / /)
   -------------------------------------------------------------------------- */
function initPalette() {
	const backdrop = qs("[data-palette-backdrop]");
	const palette = document.getElementById("command-palette");
	const input = document.getElementById("palette-input");
	const results = document.getElementById("palette-results");
	if (!backdrop || !palette || !input || !results) return;

	let data = null;
	let dataPromise = null;
	let items = [];
	let activeIndex = 0;
	let lastFocus = null;

	function loadData() {
		if (data) return Promise.resolve(data);
		if (!dataPromise) {
			dataPromise = fetch("/api/sidebar", { headers: { Accept: "application/json" } })
				.then(function (response) {
					if (!response.ok) throw new Error("sidebar " + response.status);
					return response.json();
				})
				.then(function (payload) {
					data = payload;
					window.nodusSidebarData = payload;
					return payload;
				})
				.catch(function () {
					dataPromise = null;
					return null;
				});
		}
		return dataPromise;
	}

	function staticCommands() {
		const commands = [
			{ type: "Action", label: "Nouvelle fiche", keywords: "creer creer kb nouvelle incident", run: function () { window.location.href = "/kb/new"; } },
			{ type: "Action", label: "Nouvelle note libre", keywords: "note libre quick", run: function () { window.location.href = "/kb/new/quick"; } },
			{ type: "Navigation", label: "Ouvrir le graphe", keywords: "graphe graph network", run: function () { window.location.href = "/kb/graph"; } },
			{ type: "Navigation", label: "Ouvrir le journal", keywords: "journal daily logseq", run: function () { window.location.href = "/journal"; } },
			{ type: "Navigation", label: "Ouvrir l'aide-mémoire SAP", keywords: "aide memoire cheatsheet sap transactions tables", run: function () { window.location.href = "/cheatsheet"; } },
			{ type: "Navigation", label: "Ouvrir l'aide", keywords: "aide help guide documentation raccourcis tutoriel", run: function () { window.location.href = "/aide"; } },
			{ type: "Navigation", label: "Recherche avancée dans les KB", keywords: "recherche search plein texte", run: function () { window.location.href = "/kb/search"; } },
			{ type: "Vue", label: "Vue Côte à côte", keywords: "vue split lecteur", run: function () { setView("split"); } },
			{ type: "Vue", label: "Vue Grille", keywords: "vue grille cartes", run: function () { setView("grid"); } },
			{ type: "Vue", label: "Vue Tableau", keywords: "vue tableau liste", run: function () { setView("table"); } },
			{
				type: "Thème",
				label: "Basculer Polar Night / Snow Storm",
				keywords: "theme clair sombre dark light",
				run: function () { toggleTheme(); },
			},
		];
		return commands;
	}

	function setView(view) {
		if (typeof window.nodusSetView === "function") {
			window.nodusSetView(view);
			return;
		}
		try {
			localStorage.setItem("nodus-view", view);
		} catch (error) {
			void error;
		}
		if (window.location.pathname !== "/") window.location.href = "/";
	}

	function buildItems(query) {
		const tokens = query.toLowerCase().split(/\s+/).filter(Boolean);
		const all = [];
		staticCommands().forEach(function (cmd) {
			all.push({
				kind: cmd.type,
				label: cmd.label,
				search: (cmd.label + " " + cmd.keywords).toLowerCase(),
				run: cmd.run,
			});
		});
		if (data && Array.isArray(data.kbs)) {
			data.kbs.forEach(function (kb) {
				all.push({
					kind: "Fiche",
					id: kb.id,
					label: kb.title || "Sans titre",
					search: (kb.id + " " + (kb.title || "")).toLowerCase(),
					run: function () {
						window.location.href = "/kb/detail?id=" + encodeURIComponent(kb.id);
					},
				});
				if (kb.response && kb.response.trim() !== "") {
					all.push({
						kind: "Copier",
						id: kb.id,
						label: "Copier la réponse — " + kb.id,
						search: ("copier reponse response " + kb.id + " " + (kb.title || "")).toLowerCase(),
						run: function () {
							copyText(kb.response).then(function () {
								toast("Réponse de " + kb.id + " copiée", "success");
							}).catch(function () {
								toast("Impossible de copier la réponse", "error");
							});
						},
					});
				}
			});
		}
		if (!tokens.length) return all;
		return all.map(function (item) {
			let score = 0;
			const haystack = item.search;
			const matched = tokens.every(function (token) {
				const idx = haystack.indexOf(token);
				if (idx < 0) return false;
				score += idx === 0 ? 10 : 3;
				return true;
			});
			if (!matched) return null;
			if (item.id) score += 2;
			return { item: item, score: score };
		}).filter(Boolean).sort(function (a, b) {
			return b.score - a.score;
		}).map(function (entry) {
			return entry.item;
		});
	}

	function render() {
		const query = input.value.trim();
		items = buildItems(query).slice(0, 40);
		activeIndex = 0;
		results.replaceChildren();
		if (!items.length) {
			const li = el("li", "palette-empty", "Aucun résultat.");
			results.appendChild(li);
			input.setAttribute("aria-activedescendant", "");
			return;
		}
		items.forEach(function (item, index) {
			const li = document.createElement("li");
			li.setAttribute("role", "presentation");
			const button = el("button", "palette-result");
			button.type = "button";
			button.id = "palette-option-" + index;
			button.setAttribute("role", "option");
			button.setAttribute("aria-selected", index === activeIndex ? "true" : "false");
			if (item.id) button.appendChild(el("span", "palette-result-id", item.id));
			button.appendChild(el("span", "palette-result-label", item.label));
			button.appendChild(el("span", "palette-result-type", item.kind));
			button.addEventListener("click", function () {
				runItem(index);
			});
			li.appendChild(button);
			results.appendChild(li);
		});
		syncActive();
	}

	function syncActive() {
		qsa(".palette-result", results).forEach(function (button, index) {
			button.setAttribute("aria-selected", index === activeIndex ? "true" : "false");
			if (index === activeIndex) {
				input.setAttribute("aria-activedescendant", button.id);
				if (button.scrollIntoView) button.scrollIntoView({ block: "nearest" });
			}
		});
	}

	function runItem(index) {
		const item = items[index];
		if (!item) return;
		close();
		item.run();
	}

	function open() {
		if (backdrop.hidden === false) return;
		lastFocus = document.activeElement;
		backdrop.hidden = false;
		input.value = "";
		input.focus();
		render();
		loadData().then(function () {
			if (!backdrop.hidden) render();
		});
	}

	function close() {
		if (backdrop.hidden !== false) return;
		backdrop.hidden = true;
		if (lastFocus && typeof lastFocus.focus === "function") lastFocus.focus();
		lastFocus = null;
	}

	loadData();

	qsa("[data-open-palette]").forEach(function (button) {
		button.addEventListener("click", open);
	});
	backdrop.addEventListener("click", function (event) {
		if (event.target === backdrop) close();
	});
	input.addEventListener("input", render);
	input.addEventListener("keydown", function (event) {
		if (event.key === "ArrowDown") {
			event.preventDefault();
			activeIndex = Math.min(items.length - 1, activeIndex + 1);
			syncActive();
		} else if (event.key === "ArrowUp") {
			event.preventDefault();
			activeIndex = Math.max(0, activeIndex - 1);
			syncActive();
		} else if (event.key === "Enter") {
			event.preventDefault();
			runItem(activeIndex);
		} else if (event.key === "Escape") {
			event.preventDefault();
			close();
		}
	});
	document.addEventListener("keydown", function (event) {
		if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
			event.preventDefault();
			if (backdrop.hidden === false) close();
			else open();
			return;
		}
		if (event.key === "Escape" && backdrop.hidden === false) {
			event.preventDefault();
			close();
			return;
		}
		if (event.key === "/" && backdrop.hidden !== false && !isEditable(document.activeElement) && !event.ctrlKey && !event.metaKey && !event.altKey) {
			event.preventDefault();
			open();
			return;
		}
		if (event.key === "?" && backdrop.hidden !== false && !isEditable(document.activeElement) && !event.ctrlKey && !event.metaKey && !event.altKey) {
			event.preventDefault();
			window.location.href = "/aide";
		}
	});

	window.nodusOpenPalette = open;
	window.nodusClosePalette = close;
}

/* --------------------------------------------------------------------------
   Barre latérale : compteurs, raccourcis de tags
   -------------------------------------------------------------------------- */
const SIDEBAR_TOP_TAGS = 8;

/* collapsedSidebarTags garde les tags les plus fréquents (déjà triés par
   l'API) et place en tête un tag actif hors du top pour que le filtre
   reste visible sans défilement. */
function collapsedSidebarTags(tags, activeTags) {
	const top = tags.slice(0, SIDEBAR_TOP_TAGS);
	const topNames = new Set(top.map(function (tag) { return tag.name; }));
	const activeExtras = tags.filter(function (tag) {
		return activeTags.includes(tag.name) && !topNames.has(tag.name);
	});
	return activeExtras.concat(top);
}

function sidebarTagLink(tag, activeTags) {
	const link = el("a", "tag-shortcut");
	link.href = "/?tag=" + encodeURIComponent(tag.name);
	link.title = tag.name;
	if (activeTags.includes(tag.name)) {
		link.setAttribute("aria-current", "page");
	}
	link.appendChild(el("span", "tag-shortcut-name", tag.name));
	link.appendChild(el("span", "nav-count tabular", String(tag.count)));
	return link;
}

function initSidebarData() {
	const tagsHost = qs("[data-sidebar-tags]");
	const navKB = qs('[data-nav-count="kb"]');
	const navJournal = qs('[data-nav-count="journal"]');
	let tagsExpanded = false;

	function renderTags(payload, activeTags, untaggedActive, focusToggle) {
		tagsHost.replaceChildren();
		const allTags = payload.tags || [];
		const list = el("div", "sidebar-tags-list");
		list.id = "sidebar-tags-list";
		const visible = tagsExpanded ? allTags : collapsedSidebarTags(allTags, activeTags);
		visible.forEach(function (tag) {
			list.appendChild(sidebarTagLink(tag, activeTags));
		});
		if (payload.untaggedCount > 0) {
			const link = el("a", "tag-shortcut");
			link.href = "/?sans_tag=1";
			if (untaggedActive) link.setAttribute("aria-current", "page");
			link.appendChild(el("span", "tag-shortcut-name", "Sans tag"));
			link.appendChild(el("span", "nav-count tabular", String(payload.untaggedCount)));
			list.appendChild(link);
		}
		tagsHost.appendChild(list);
		if (allTags.length > SIDEBAR_TOP_TAGS) {
			const toggle = el("button", "tag-more", tagsExpanded ? "Réduire les tags" : "Tous les tags (" + allTags.length + ")");
			toggle.type = "button";
			toggle.dataset.tagMore = "1";
			toggle.setAttribute("aria-expanded", tagsExpanded ? "true" : "false");
			toggle.setAttribute("aria-controls", "sidebar-tags-list");
			toggle.addEventListener("click", function () {
				tagsExpanded = !tagsExpanded;
				renderTags(payload, activeTags, untaggedActive, true);
			});
			tagsHost.appendChild(toggle);
			if (focusToggle) toggle.focus();
		}
	}

	function update(payload) {
		if (!payload) return;
		if (navKB) navKB.textContent = String(payload.kbCount || 0);
		if (navJournal) {
			const count = payload.journalCount || 0;
			navJournal.textContent = count > 0 ? String(count) : "";
		}
		if (!tagsHost) return;
		const params = new URLSearchParams(window.location.search);
		const activeTags = params.getAll("tag");
		const untaggedActive = params.get("sans_tag") === "1";
		renderTags(payload, activeTags, untaggedActive, false);
	}

	if (window.nodusSidebarData) {
		update(window.nodusSidebarData);
		return;
	}
	fetch("/api/sidebar", { headers: { Accept: "application/json" } })
		.then(function (response) {
			if (!response.ok) throw new Error("sidebar " + response.status);
			return response.json();
		})
		.then(function (payload) {
			window.nodusSidebarData = payload;
			update(payload);
		})
		.catch(function () {
			/* La navigation reste utilisable sans compteurs. */
		});
}

/* --------------------------------------------------------------------------
   Bibliothèque locale (File System Access) — monde étanche
   -------------------------------------------------------------------------- */
function initLocalLibrary() {
	const connectButtons = qsa("[data-local-connect]");
	const hasLocalUI = connectButtons.length > 0 || qs("[data-local-block]");
	if (!hasLocalUI) return;

	function setStatus(text) {
		qsa("[data-local-status]").forEach(function (node) {
			node.textContent = text || "";
		});
	}

	function revealBlocks() {
		qsa("[data-local-block]").forEach(function (block) {
			block.hidden = false;
		});
	}

	const toggle = document.getElementById("kb-local-save");

	if (typeof window.showDirectoryPicker !== "function" || !window.isSecureContext) {
		// Navigateur sans File System Access ou origine non sécurisée :
		// seule la barre d'information est révélée, les actions disparaissent.
		const bar = qs("[data-local-bar]");
		if (bar) {
			bar.hidden = false;
			qsa("[data-local-connect]", bar).forEach(function (button) {
				button.hidden = true;
			});
		}
		qsa("[data-local-connect]").forEach(function (button) {
			if (!bar || !bar.contains(button)) button.hidden = true;
		});
		qsa(".local-block").forEach(function (block) {
			block.hidden = true;
		});
		if (!window.isSecureContext) {
			setStatus("Articles locaux indisponibles : connexion sécurisée requise (https:// ou http://localhost).");
		} else {
			setStatus("Articles locaux indisponibles : Chrome ou Edge requis (File System Access).");
		}
		return;
	}

	let dir = null;
	let entries = [];
	const DB_NAME = "grz-local-kb";
	const DB_STORE = "handles";
	const DB_KEY = "library";

	function openDB() {
		return new Promise(function (resolve, reject) {
			const req = indexedDB.open(DB_NAME, 1);
			req.onupgradeneeded = function () {
				req.result.createObjectStore(DB_STORE);
			};
			req.onsuccess = function () {
				resolve(req.result);
			};
			req.onerror = function () {
				reject(req.error || new Error("indexedDB"));
			};
		});
	}

	function readStoredHandle() {
		return openDB().then(function (db) {
			return new Promise(function (resolve, reject) {
				const req = db.transaction(DB_STORE).objectStore(DB_STORE).get(DB_KEY);
				req.onsuccess = function () {
					resolve(req.result || null);
				};
				req.onerror = function () {
					reject(req.error);
				};
			});
		}).catch(function () {
			return null;
		});
	}

	function storeHandle(handle) {
		return openDB().then(function (db) {
			return new Promise(function (resolve, reject) {
				const tx = db.transaction(DB_STORE, "readwrite");
				tx.objectStore(DB_STORE).put(handle, DB_KEY);
				tx.oncomplete = function () {
					resolve();
				};
				tx.onerror = function () {
					reject(tx.error);
				};
			});
		}).catch(function () {
			/* persistance best-effort */
		});
	}

	function granted(handle) {
		return handle.queryPermission({ mode: "readwrite" }).then(function (state) {
			return state === "granted";
		});
	}

	function connect() {
		return window.showDirectoryPicker({ id: "grz-local-kb", mode: "readwrite", startIn: "documents" })
			.then(function (handle) {
				return granted(handle).then(function (ok) {
					if (!ok) {
						setStatus("Autorisation refusée pour ce dossier.");
						return;
					}
					dir = handle;
					return storeHandle(dir).then(function () {
						revealBlocks();
						return refreshIndex();
					});
				});
			})
			.catch(function (error) {
				if (error && error.name === "AbortError") return;
				setStatus("Connexion impossible : " + ((error && error.message) || error));
				toast("Connexion au dossier local impossible", "error");
			});
	}

	qsa("[data-local-connect]").forEach(function (button) {
		button.addEventListener("click", function () {
			connect();
		});
	});

	function dateOf(entry) {
		if (!entry.modified) return "";
		return new Date(entry.modified).toISOString().slice(0, 10);
	}

	function truncateTo(text, max) {
		if (!text || text.length <= max) return text || "";
		return text.slice(0, max) + "...";
	}

	function searchKey(entry) {
		const tagList = (entry.parsed.tags || []).join(" ");
		const codes = (entry.parsed.tcodes || []).join(" ");
		return (entry.id + " " + (entry.parsed.title || "") + " " + tagList + " " + codes).toLowerCase();
	}

	function localIsComplete(parsed) {
		return Boolean((parsed.erreur || "").trim() && (parsed.notes || "").trim() && (parsed.resolution || "").trim());
	}

	// T-codes affichés : on masque ceux déjà présents comme tag (doublon
	// ex. tag « mm01 » + T-code « MM01 »), sans toucher au préremplissage
	// d'édition qui consomme parsed.tcodes brut.
	function visibleTCodes(parsed) {
		const tags = (parsed.tags || []).map(function (tag) {
			return String(tag).toLowerCase();
		});
		return (parsed.tcodes || []).filter(function (code) {
			return tags.indexOf(String(code).toLowerCase()) === -1;
		});
	}

	function setSortAttrs(node, entry) {
		const tags = entry.parsed.tags || [];
		const codes = visibleTCodes(entry.parsed);
		const modified = entry.modified ? Math.floor(new Date(entry.modified).getTime() / 1000) : 0;
		node.setAttribute("data-sort-id", entry.id.toLowerCase());
		node.setAttribute("data-sort-module", (entry.parsed.moduleLabel || "").toLowerCase());
		node.setAttribute("data-sort-title", (entry.parsed.title || "Sans titre renseigné").toLowerCase());
		node.setAttribute("data-sort-tag", (tags[0] || "—").toLowerCase());
		node.setAttribute("data-sort-tcodes", codes.join(" ").toLowerCase());
		node.setAttribute("data-sort-modified", String(modified));
	}

	function purgeLocal() {
		qsa("[data-local-entry]").forEach(function (node) {
			node.remove();
		});
	}

	function workspace() {
		return document.getElementById("kb-workspace");
	}

	function renderLocal() {
		purgeLocal();
		const ws = workspace();
		if (!ws) return;
		if (ws.getAttribute("data-server-filter") === "1") return;

		if (entries.length > 0) {
			ws.hidden = false;
			const host = document.getElementById("kb-workspace-host");
			if (host) host.hidden = false;
			const empty = document.getElementById("kb-empty");
			if (empty) empty.hidden = true;
		}

		const list = document.getElementById("kb-list");
		const grid = document.getElementById("kb-grid");
		const tbody = document.getElementById("kb-table-rows");
		entries.forEach(function (entry) {
			if (list) list.appendChild(localListItem(entry));
			if (grid) grid.appendChild(localCard(entry));
			if (tbody) tbody.appendChild(localRow(entry));
		});
		if (window.nodusRefreshKB) window.nodusRefreshKB();
		if (window.grzFuzzyRefresh) window.grzFuzzyRefresh();
		if (entries.length) setStatus("Dossier connecté : " + dir.name + " — " + entries.length + " article(s) local(aux)");
	}

	function baseItemAttrs(node, entry) {
		node.setAttribute("data-local-entry", "1");
		node.setAttribute("data-kb-open", entry.id);
		node.setAttribute("data-search", searchKey(entry));
		node.setAttribute("data-status", localIsComplete(entry.parsed) ? "complete" : "incomplete");
		setSortAttrs(node, entry);
	}

	function localMeta(entry) {
		const meta = el("span", "kb-item-meta");
		meta.appendChild(el("span", "kb-meta-id", entry.id));
		if (entry.parsed.moduleLabel) {
			meta.appendChild(el("span", "meta-sep", "·"));
			meta.appendChild(el("span", "kb-meta-module", entry.parsed.moduleLabel));
		}
		const tags = entry.parsed.tags || [];
		if (tags.length) {
			meta.appendChild(el("span", "meta-sep", "·"));
			meta.appendChild(el("span", "kb-meta-tag", tags[0]));
		}
		return meta;
	}

	function localListItem(entry) {
		const item = el("a", "kb-item");
		item.href = "/kb/detail?id=" + encodeURIComponent(entry.id) + "#local";
		baseItemAttrs(item, entry);
		const head = el("span", "kb-item-head");
		head.appendChild(localMeta(entry));
		const date = dateOf(entry);
		if (date) head.appendChild(el("span", "kb-item-date tabular", date));
		item.appendChild(head);
		const title = el("span", "kb-item-title" + (entry.parsed.fallback ? " is-fallback" : ""), entry.parsed.title || "Sans titre renseigné");
		item.appendChild(title);
		const foot = el("span", "kb-item-foot");
		const complete = localIsComplete(entry.parsed);
		foot.appendChild(el("span", "kb-state " + (complete ? "kb-state-complete" : "kb-state-incomplete"), complete ? "Complète" : "À compléter"));
		const codes = visibleTCodes(entry.parsed);
		if (codes.length) {
			foot.appendChild(el("span", "meta-sep", "·"));
			foot.appendChild(el("span", "kb-item-tcode mono", codes[0]));
		}
		item.appendChild(foot);
		return item;
	}

	function localCard(entry) {
		const card = el("a", "kb-card");
		card.href = "/kb/detail?id=" + encodeURIComponent(entry.id) + "#local";
		baseItemAttrs(card, entry);
		const head = el("span", "kb-card-head");
		head.appendChild(localMeta(entry));
		const date = dateOf(entry);
		if (date) head.appendChild(el("span", "kb-card-date tabular", date));
		card.appendChild(head);
		card.appendChild(el("span", "kb-card-title" + (entry.parsed.fallback ? " is-fallback" : ""), entry.parsed.title || "Sans titre renseigné"));
		if (entry.parsed.excerpt) card.appendChild(el("span", "kb-card-excerpt", entry.parsed.excerpt));
		const foot = el("span", "kb-card-foot");
		const complete = localIsComplete(entry.parsed);
		foot.appendChild(el("span", "kb-state " + (complete ? "kb-state-complete" : "kb-state-incomplete"), complete ? "Complète" : "À compléter"));
		const tags = entry.parsed.tags || [];
		if (tags.length) {
			foot.appendChild(el("span", "meta-sep", "·"));
			foot.appendChild(el("span", "kb-card-tag mono", tags.join(" · ")));
		}
		const codes = visibleTCodes(entry.parsed);
		if (codes.length) {
			foot.appendChild(el("span", "meta-sep", "·"));
			foot.appendChild(el("span", "kb-card-tcode mono", codes.join(" ")));
		}
		card.appendChild(foot);
		return card;
	}

	function localRow(entry) {
		const tr = el("tr", "kb-row");
		baseItemAttrs(tr, entry);
		const tdId = el("td", "td-id");
		const link = el("a", "mono id-link", entry.id);
		link.href = "/kb/detail?id=" + encodeURIComponent(entry.id) + "#local";
		tdId.appendChild(link);
		tr.appendChild(tdId);
		tr.appendChild(el("td", "td-module", entry.parsed.moduleLabel || "—"));
		const tdTitle = el("td", "td-title");
		tdTitle.appendChild(el("div", "truncate", truncateTo(entry.parsed.title || "Sans titre renseigné", 90)));
		tr.appendChild(tdTitle);
		const tags = entry.parsed.tags || [];
		tr.appendChild(el("td", "td-tag mono", tags.length ? tags[0] : "—"));
		const codes = visibleTCodes(entry.parsed);
		tr.appendChild(el("td", "td-tcode mono", codes.length ? codes[0] : "—"));
		const tdDate = el("td", "td-date tabular");
		const date = dateOf(entry);
		if (date) tdDate.appendChild(el("span", "", date));
		tr.appendChild(tdDate);
		return tr;
	}

	async function loadEntry(id, handle) {
		const file = await handle.getFile();
		const raw = await file.text();
		const response = await fetch("/kb/local/parse", {
			method: "POST",
			headers: { "Content-Type": "text/markdown; charset=utf-8" },
			body: raw,
		});
		if (!response.ok) return;
		const parsed = await response.json();
		entries.push({ id: id, parsed: parsed, modified: file.lastModified });
	}

	function refreshIndex() {
		if (!dir) return Promise.resolve();
		entries = [];
		const jobs = [];
		const iterator = dir.values();
		function walk() {
			return iterator.next().then(function (result) {
				if (result.done) return null;
				const handle = result.value;
				const name = handle.name;
				if (handle.kind === "file" && /\.md$/.test(name) && name.indexOf("journal-") !== 0) {
					jobs.push(loadEntry(name.slice(0, -3), handle));
				}
				return walk();
			});
		}
		return walk().then(function () {
			return Promise.all(jobs);
		}).then(function () {
			entries.sort(function (a, b) {
				return b.modified - a.modified;
			});
			renderLocal();
		}).catch(function (error) {
			setStatus("Lecture du dossier impossible : " + ((error && error.message) || error));
		});
	}

	function localEntryByID(id) {
		for (let i = 0; i < entries.length; i++) {
			if (entries[i].id === id) return entries[i];
		}
		return null;
	}

	function localWikilinks(text) {
		const out = [];
		const seen = {};
		const re = /\[\[([A-Za-z0-9_-]+)\]\]/g;
		let match;
		while ((match = re.exec(text || "")) !== null) {
			if (!seen[match[1]]) {
				seen[match[1]] = true;
				out.push(match[1]);
			}
		}
		return out;
	}

	function sectionTitle(title, danger) {
		const head = el("div", "reader-section-head");
		head.appendChild(el("h2", "reader-section-title" + (danger ? " is-danger" : ""), title));
		return head;
	}

	function buildLocalPanel(entry, rendered) {
		const parsed = entry.parsed;
		const codes = visibleTCodes(parsed);
		const panel = el("article", "kb-reader");
		panel.id = "kb-panel";
		panel.setAttribute("data-kb-id", entry.id);
		panel.setAttribute("data-kb-module", parsed.moduleLabel || "");

		const bar = el("div", "kb-reader-bar");
		const idGroup = el("div", "kb-reader-idgroup");
		idGroup.appendChild(el("span", "kb-reader-id mono", entry.id));
		idGroup.appendChild(el("span", "kb-reader-module", "Article local"));
		bar.appendChild(idGroup);
		const actions = el("nav", "kb-reader-actions");
		actions.setAttribute("aria-label", "Actions de la fiche");
		const wikiBtn = el("button", "btn btn-ghost btn-sm", "[[…]] Wikilink");
		wikiBtn.type = "button";
		wikiBtn.setAttribute("data-copy-wikilink", "[[" + entry.id + "]]");
		actions.appendChild(wikiBtn);
		const editLink = el("a", "btn btn-ghost btn-sm", "Modifier");
		editLink.href = "/kb/new?local=1&id=" + encodeURIComponent(entry.id);
		actions.appendChild(editLink);
		bar.appendChild(actions);
		panel.appendChild(bar);

		panel.appendChild(el("h1", "kb-reader-title mono", entry.id));
		const meta = el("p", "kb-reader-meta");
		const complete = localIsComplete(parsed);
		meta.appendChild(el("span", "kb-state " + (complete ? "kb-state-complete" : "kb-state-incomplete"), complete ? "Complète" : "À compléter"));
		if (parsed.moduleLabel) {
			meta.appendChild(el("span", "meta-sep", "·"));
			meta.appendChild(el("span", "", parsed.moduleLabel));
		}
		(parsed.tags || []).forEach(function (tag) {
			meta.appendChild(el("span", "meta-sep", "·"));
			meta.appendChild(el("span", "tag-link mono", tag));
		});
		codes.forEach(function (code) {
			meta.appendChild(el("span", "meta-sep", "·"));
			const btn = el("button", "tcode-plain mono");
			btn.type = "button";
			btn.setAttribute("data-tcode", code);
			btn.setAttribute("aria-label", "Copier le T-code " + code);
			const label = el("span", "tcode-chip-label", code);
			btn.appendChild(label);
			meta.appendChild(btn);
		});
		const date = dateOf(entry);
		if (date) {
			meta.appendChild(el("span", "meta-sep", "·"));
			meta.appendChild(el("span", "kb-reader-updated", "Mis à jour " + date));
		}
		panel.appendChild(meta);

		if ((parsed.erreur || "").trim()) {
			const section = el("section", "reader-section");
			const head = sectionTitle("Symptôme / message d'erreur", true);
			const copy = el("button", "btn btn-ghost btn-sm", "Copier le message");
			copy.type = "button";
			copy.setAttribute("data-copy-target", "#kb-local-error-text");
			copy.setAttribute("data-copy-toast", "Message d'erreur copié");
			head.appendChild(copy);
			section.appendChild(head);
			const pre = el("pre", "kb-error-box mono", parsed.erreur);
			pre.id = "kb-local-error-text";
			section.appendChild(pre);
			panel.appendChild(section);
		}

		const notesSection = el("section", "reader-section");
		notesSection.appendChild(sectionTitle("Notes & diagnostic", false));
		if ((parsed.notes || "").trim()) {
			const notes = el("div", "md");
			notes.innerHTML = rendered.notesHTML || "";
			notesSection.appendChild(notes);
		} else {
			notesSection.appendChild(el("p", "reader-empty-inline", "Aucune note de diagnostic pour l'instant."));
		}
		panel.appendChild(notesSection);

		const resSection = el("section", "reader-section");
		if ((parsed.resolution || "").trim()) {
			const head = sectionTitle("Résolution & modèle de réponse", false);
			const copy = el("button", "btn btn-ghost btn-sm", "Copier la réponse");
			copy.type = "button";
			copy.setAttribute("data-copy-target", "#kb-local-resolution-text");
			copy.setAttribute("data-copy-toast", "Réponse copiée");
			head.appendChild(copy);
			resSection.appendChild(head);
			const box = el("div", "reader-resolution-box");
			const md = el("div", "md");
			md.id = "kb-local-resolution-text";
			md.innerHTML = rendered.resolutionHTML || "";
			box.appendChild(md);
			resSection.appendChild(box);
		} else {
			resSection.appendChild(sectionTitle("Résolution & modèle de réponse", false));
			const empty = el("div", "reader-empty-state");
			empty.appendChild(el("p", "reader-empty-inline", "Aucune résolution enregistrée : complétez la fiche pour capitaliser la solution et le modèle de réponse."));
			const edit = el("a", "btn btn-secondary btn-sm", "Compléter la fiche");
			edit.href = "/kb/new?local=1&id=" + encodeURIComponent(entry.id);
			empty.appendChild(edit);
			resSection.appendChild(empty);
		}
		panel.appendChild(resSection);

		const connSection = el("section", "reader-section");
		connSection.appendChild(sectionTitle("Connexions & contexte", false));
		const connGrid = el("div", "conn-grid");
		let hasConn = false;
		const outgoing = localWikilinks((parsed.notes || "") + "\n" + (parsed.resolution || ""));
		if (outgoing.length) {
			hasConn = true;
			const group = el("div", "conn-group");
			group.appendChild(el("h3", "conn-title", "Liens sortants"));
			const list = el("ul", "conn-list");
			outgoing.forEach(function (target) {
				const li = el("li", "conn-item");
				const local = localEntryByID(target);
				const link = el("a", "conn-link mono" + (local ? "" : " is-missing"), target);
				link.href = "/kb/detail?id=" + encodeURIComponent(target);
				if (local) link.setAttribute("data-local-open", target);
				li.appendChild(link);
				list.appendChild(li);
			});
			group.appendChild(list);
			connGrid.appendChild(group);
		}
		const incoming = [];
		entries.forEach(function (other) {
			if (other.id === entry.id) return;
			const text = (other.parsed.notes || "") + "\n" + (other.parsed.resolution || "");
			if (text.indexOf("[[" + entry.id + "]]") >= 0) incoming.push(other.id);
		});
		if (incoming.length) {
			hasConn = true;
			const group = el("div", "conn-group");
			group.appendChild(el("h3", "conn-title", "Fiches entrantes"));
			const list = el("ul", "conn-list");
			incoming.forEach(function (sourceId) {
				const li = el("li", "conn-item");
				const link = el("a", "conn-link mono", sourceId);
				link.href = "/kb/detail?id=" + encodeURIComponent(sourceId);
				link.setAttribute("data-local-open", sourceId);
				li.appendChild(link);
				list.appendChild(li);
			});
			group.appendChild(list);
			connGrid.appendChild(group);
		}
		if (!hasConn) connGrid.appendChild(el("p", "reader-empty-inline", "Aucune connexion pour l'instant."));
		connSection.appendChild(connGrid);
		panel.appendChild(connSection);

		panel.addEventListener("click", function (event) {
			const localLink = event.target.closest ? event.target.closest("[data-local-open]") : null;
			if (!localLink) return;
			event.preventDefault();
			const inDrawer = Boolean(panel.closest("#kb-drawer-body"));
			openLocalEntry(localLink.getAttribute("data-local-open"), { mode: inDrawer ? "drawer" : "reader", trigger: localLink });
		});

		const foot = el("footer", "kb-reader-foot");
		const delForm = el("div", "delete-form");
		const delTrigger = el("button", "btn btn-ghost btn-sm danger-link", "Supprimer la fiche");
		delTrigger.type = "button";
		delTrigger.setAttribute("data-local-delete-trigger", "1");
		const confirmBox = el("span", "delete-confirm");
		confirmBox.hidden = true;
		confirmBox.appendChild(el("span", "delete-confirm-text", "Supprimer définitivement " + entry.id + ".md ?"));
		const confirmBtn = el("button", "btn btn-danger btn-sm", "Confirmer");
		confirmBtn.type = "button";
		confirmBtn.addEventListener("click", function () {
			removeEntry(entry.id);
		});
		const cancelBtn = el("button", "btn btn-secondary btn-sm", "Annuler");
		cancelBtn.type = "button";
		cancelBtn.addEventListener("click", function () {
			confirmBox.hidden = true;
			delTrigger.hidden = false;
			delTrigger.focus();
		});
		delTrigger.addEventListener("click", function () {
			delTrigger.hidden = true;
			confirmBox.hidden = false;
			confirmBtn.focus();
		});
		confirmBox.appendChild(confirmBtn);
		confirmBox.appendChild(cancelBtn);
		delForm.appendChild(delTrigger);
		delForm.appendChild(confirmBox);
		foot.appendChild(delForm);
		panel.appendChild(foot);

		return panel;
	}

	async function openLocalEntry(id, options) {
		const entry = localEntryByID(id);
		if (!entry) return;
		options = options || {};
		const notes = entry.parsed.notes || "";
		const resolution = entry.parsed.resolution || "";
		let rendered = { notesHTML: "", resolutionHTML: "" };
		if (notes.trim() || resolution.trim()) {
			let response;
			try {
				response = await fetch("/kb/local/render", {
					method: "POST",
					headers: { "Content-Type": "application/json; charset=utf-8" },
					body: JSON.stringify({ notes: notes, resolution: resolution }),
				});
			} catch (error) {
				toast("Affichage local impossible : serveur de rendu injoignable.", "error");
				return;
			}
			if (!response.ok) {
				toast("Affichage local impossible : serveur de rendu indisponible (" + response.status + ").", "error");
				return;
			}
			rendered = await response.json();
		}
		const panel = buildLocalPanel(entry, rendered);
		if (options.mode === "drawer" && window.nodusDrawer) {
			window.nodusDrawer.openNode(id, panel, options.trigger || document.activeElement, entry.parsed.moduleLabel || "");
			return;
		}
		const host = document.getElementById("kb-reader-host");
		if (host) {
			host.replaceChildren(panel);
			host.scrollTop = 0;
			const readerPane = host.closest(".kb-reader-pane");
			if (readerPane) readerPane.scrollTop = 0;
			document.dispatchEvent(new CustomEvent("nodus:panel-loaded", { detail: { id: id, host: host } }));
		}
	}
	window.nodusOpenLocalEntry = openLocalEntry;

	async function removeEntry(id) {
		if (!dir) return;
		try {
			await dir.removeEntry(id + ".md");
			if (window.nodusDrawer) window.nodusDrawer.close();
			toast("Fichier local " + id + ".md supprimé", "success");
			await refreshIndex();
		} catch (error) {
			toast("Suppression impossible : " + ((error && error.message) || error), "error");
		}
	}

	// Découverte d'un handle persisté : permission fraîche requise, sinon
	// reconnexion explicite par clic (jamais de demande silencieuse).
	const discovery = readStoredHandle().then(function (handle) {
		if (!handle) {
			setStatus("Aucun dossier connecté : cliquez sur « Dossier local » pour afficher vos articles.");
			return;
		}
		return granted(handle).then(function (ok) {
			if (ok) {
				dir = handle;
				return refreshIndex();
			}
			setStatus("Dossier connu : cliquez sur « Dossier local » pour le reconnecter.");
		});
	}).catch(function () {
		/* IndexedDB indisponible : la connexion reste manuelle. */
	});

	revealBlocks();

	// Pré-remplissage du mode édition locale (?local=1&id=…).
	const params = new URLSearchParams(window.location.search);
	const editingLocal = params.get("local") === "1";
	if (editingLocal && toggle) {
		toggle.checked = true;
		const block = toggle.closest("[data-local-block]");
		if (block) block.hidden = false;
		discovery.then(async function () {
			if (!dir) {
				setStatus("Dossier non connecté : l'enregistrement restera en attente (connectez le dossier puis rechargez).");
				return;
			}
			const id = params.get("id");
			if (!id || !/^[A-Za-z0-9_-]+$/.test(id)) return;
			const form = qs("form[data-local-save]");
			if (!form) return;
			let handle;
			try {
				handle = await dir.getFileHandle(id + ".md");
			} catch (error) {
				void error;
				return;
			}
			const raw = await (await handle.getFile()).text();
			const response = await fetch("/kb/local/parse", {
				method: "POST",
				headers: { "Content-Type": "text/markdown; charset=utf-8" },
				body: raw,
			});
			if (!response.ok) return;
			const parsed = await response.json();
			const values = {
				erreur: parsed.erreur,
				notes: parsed.notes,
				resolution: parsed.resolution,
				tags: (parsed.tags || []).join(", "),
				titre: parsed.titre || "",
				module: parsed.module || "",
				tcodes: (parsed.tcodes || []).join(", "),
				link: parsed.link || "",
			};
			Object.keys(values).forEach(function (name) {
				const field = form.elements[name];
				if (field && values[name]) field.value = values[name];
			});
			if (!parsed.erreur && !parsed.resolution) {
				const noteBtn = qs('[data-editor-mode="note"]');
				if (noteBtn) noteBtn.click();
			}
		});
	}

	function setBusy(form, busy) {
		qsa('button[type="submit"]', form).forEach(function (button) {
			button.disabled = busy;
		});
	}

	function showFormMessage(text, withHomeLink) {
		const zone = document.getElementById("reponse-serveur");
		if (!zone) return;
		zone.replaceChildren();
		zone.appendChild(document.createTextNode(text));
		if (withHomeLink) {
			zone.appendChild(document.createTextNode(" "));
			const link = el("a", "", "Voir mes articles");
			link.href = "/";
			zone.appendChild(link);
		}
	}

	async function saveLocal(form) {
		setBusy(form, true);
		try {
			if (!dir) {
				showFormMessage("Dossier local non connecté : enregistrement en attente (bouton « Connecter »).");
				return;
			}
			const formData = new FormData(form);
			const paramsBody = new URLSearchParams();
			formData.forEach(function (value, key) {
				if (typeof value === "string") paramsBody.append(key, value);
			});
			const id = String(formData.get("id") || "").trim();
			const response = await fetch("/kb/local/serialize", {
				method: "POST",
				headers: { "Content-Type": "application/x-www-form-urlencoded; charset=UTF-8" },
				body: paramsBody.toString(),
			});
			const content = await response.text();
			if (!response.ok) {
				showFormMessage(content || "Enregistrement local refusé.");
				return;
			}
			const handle = await dir.getFileHandle(id + ".md", { create: true });
			const writable = await handle.createWritable();
			await writable.write(content);
			await writable.close();
			showFormMessage("KB " + id + " enregistrée dans votre dossier local « " + dir.name + " ».", true);
			if (window.nodusSyncFieldMessages) window.nodusSyncFieldMessages();
		} catch (error) {
			showFormMessage("Enregistrement local impossible : " + ((error && error.message) || error));
		} finally {
			setBusy(form, false);
		}
	}

	document.addEventListener("submit", function (event) {
		const form = event.target;
		if (!form || !form.matches || !form.matches("form[data-local-save]")) return;
		if (!toggle || !toggle.checked) return;
		event.preventDefault();
		event.stopPropagation();
		saveLocal(form);
	}, true);
}

/* --------------------------------------------------------------------------
   Initialisation
   -------------------------------------------------------------------------- */
function boot() {
	syncThemeControls();
	qsa("[data-theme-toggle]").forEach(function (button) {
		if (button.dataset.themeBound === "1") return;
		button.dataset.themeBound = "1";
		button.addEventListener("click", toggleTheme);
	});
	initSidebarDrawer();
	initDeleteConfirm();
	initCopyDelegation();
	initFieldMessages();
	initImagePaste();
	initPalette();
	initSidebarData();
	initLocalLibrary();

	// Modules de vue (imports statiques : exécutés dans cet ordre).
	Promise.all([
		import("./kb.js").then(function (mod) { mod.initKB(); }),
		import("./editor.js").then(function (mod) { mod.initEditor(); }),
		import("./graph.js").then(function (mod) { mod.initGraph(); }),
		import("./journal.js").then(function (mod) { mod.initJournal(); }),
		import("./cheatsheet.js").then(function (mod) { mod.initCheatSheet(); }),
	]).then(function () {
		document.documentElement.setAttribute("data-app-ready", "1");
	}).catch(function (error) {
		console.error(error);
	});
}

if (document.readyState === "loading") {
	document.addEventListener("DOMContentLoaded", boot);
} else {
	boot();
}
