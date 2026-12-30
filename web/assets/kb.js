/* ==========================================================================
   Nodus — module Fiches KB : filtrage multi-critères, tri, bascule
   Split / Grille / Tableau, détection des fiches incomplètes, lecteur
   intégré (fetch /kb/panel) et ouverture en tiroir (mobile, grille, tableau).
   ========================================================================== */

function el(tag, className, text) {
	const node = document.createElement(tag);
	if (className) node.className = className;
	if (text !== undefined && text !== null) node.textContent = text;
	return node;
}

function isDesktop() {
	return window.matchMedia("(min-width: 1024px)").matches;
}

export function initKB() {
	const workspace = document.getElementById("kb-workspace");
	if (!workspace) return;

	const filterInput = document.getElementById("kb-filter");
	const clearBtn = document.querySelector("[data-kb-filter-clear]");
	const resetLink = document.getElementById("kb-reset");
	const countEl = document.getElementById("kb-count");
	const noResults = document.getElementById("kb-no-results");
	const sortSelect = document.getElementById("kb-sort");
	const readerHost = document.getElementById("kb-reader-host");
	const statusButtons = Array.prototype.slice.call(workspace.ownerDocument.querySelectorAll("[data-status-filter]"));
	const viewButtons = Array.prototype.slice.call(workspace.ownerDocument.querySelectorAll("[data-view-target]"));
	const sortButtons = Array.prototype.slice.call(workspace.ownerDocument.querySelectorAll("[data-sort-column]"));

	let statusFilter = "all";
	let sortState = { key: "modified", dir: "desc" };
	let currentId = "";
	let readerSeq = 0;

	function items() {
		return Array.prototype.slice.call(workspace.querySelectorAll("[data-kb-open]"));
	}

	function listItems() {
		const list = document.getElementById("kb-list");
		return list ? Array.prototype.slice.call(list.querySelectorAll("[data-kb-open]")) : [];
	}

	function currentView() {
		const view = workspace.getAttribute("data-kb-view");
		return view === "grid" || view === "table" ? view : "split";
	}

	function readAttr(node, key) {
		return node.getAttribute("data-sort-" + key) || "";
	}

	function compareItems(a, b) {
		const key = sortState.key;
		const va = readAttr(a, key);
		const vb = readAttr(b, key);
		let cmp;
		if (key === "modified") {
			cmp = (parseFloat(va) || 0) - (parseFloat(vb) || 0);
		} else {
			cmp = va.localeCompare(vb, "fr", { sensitivity: "base" });
		}
		if (cmp === 0) cmp = readAttr(a, "id").localeCompare(readAttr(b, "id"));
		return cmp;
	}

	function applySort() {
		const containers = [
			document.getElementById("kb-list"),
			document.getElementById("kb-grid"),
			document.getElementById("kb-table-rows"),
		];
		containers.forEach(function (container) {
			if (!container) return;
			const children = Array.prototype.slice.call(container.children).filter(function (child) {
				return child.hasAttribute && child.hasAttribute("data-sort-id");
			});
			if (children.length < 2) return;
			children.sort(compareItems);
			if (sortState.dir === "desc") children.reverse();
			children.forEach(function (child) {
				container.appendChild(child);
			});
		});
	}

	function matchesText(node, tokens) {
		if (!tokens.length) return true;
		const haystack = (node.getAttribute("data-search") || "").toLowerCase();
		return tokens.every(function (token) {
			return haystack.indexOf(token) !== -1;
		});
	}

	function applyFilter() {
		const query = filterInput ? filterInput.value.trim().toLowerCase() : "";
		const tokens = query ? query.split(/\s+/) : [];
		const all = items();
		let visibleCount = 0;

		// Compteurs du contrôle segmenté d'état (sur la liste unique).
		const textMatching = all.filter(function (node) {
			return matchesText(node, tokens);
		});
		// Chaque fiche existe dans les trois vues (liste, grille, tableau) :
		// les compteurs se calculent une seule fois par identifiant.
		const counts = { all: 0, complete: 0, incomplete: 0 };
		const counted = {};
		textMatching.forEach(function (node) {
			const id = node.getAttribute("data-kb-open") || "";
			if (id && counted[id]) return;
			if (id) counted[id] = true;
			counts.all++;
			if (node.getAttribute("data-status") === "complete") counts.complete++;
			else counts.incomplete++;
		});
		statusButtons.forEach(function (button) {
			const key = button.getAttribute("data-status-filter");
			const badge = button.querySelector(".seg-count");
			if (badge && counts[key] !== undefined) badge.textContent = String(counts[key]);
		});

		const list = listItems();
		const visibleIds = [];
		const seen = {};
		all.forEach(function (node) {
			const show = matchesText(node, tokens) &&
				(statusFilter === "all" || node.getAttribute("data-status") === statusFilter);
			node.hidden = !show;
			if (show) {
				const id = node.getAttribute("data-kb-open");
				if (id && !seen[id]) {
					seen[id] = true;
					visibleIds.push(id);
				}
			}
		});
		// Le compteur reflète la vue active (une fiche = un élément par vue).
		const activeContainer = currentView() === "grid"
			? document.getElementById("kb-grid")
			: currentView() === "table"
				? document.getElementById("kb-table-rows")
				: document.getElementById("kb-list");
		if (activeContainer) {
			visibleCount = Array.prototype.slice.call(activeContainer.querySelectorAll("[data-kb-open]")).filter(function (node) {
				return !node.hidden;
			}).length;
		}

		if (countEl) {
			countEl.textContent = visibleCount + (visibleCount > 1 ? " fiches affichées" : " fiche affichée");
		}
		if (clearBtn) clearBtn.hidden = !(filterInput && filterInput.value !== "");
		const serverFilter = workspace.getAttribute("data-server-filter") === "1";
		if (resetLink) resetLink.hidden = !(query !== "" || statusFilter !== "all" || serverFilter);
		if (noResults) {
			const active = query !== "" || statusFilter !== "all";
			noResults.hidden = !(active && visibleCount === 0);
		}

		// En split desktop, garder un lecteur cohérent avec le filtre.
		if (currentView() === "split" && isDesktop() && readerHost) {
			if (!visibleIds.length) {
				// Aucune fiche visible : on laisse le lecteur en l'état.
				return;
			}
			if (!visibleIds.includes(currentId)) {
				const next = visibleIds[0];
				markActive(next);
				loadReader(next);
			}
		}
	}

	function markActive(id) {
		items().forEach(function (node) {
			const active = node.getAttribute("data-kb-open") === id;
			node.classList.toggle("is-active", active);
			if (active) node.setAttribute("aria-current", "true");
			else node.removeAttribute("aria-current");
		});
	}

	function loadReader(id) {
		if (!readerHost) return;
		currentId = id;
		markActive(id);
		const seq = ++readerSeq;
		fetch("/kb/panel?id=" + encodeURIComponent(id), { headers: { Accept: "text/html" } })
			.then(function (response) {
				if (!response.ok) throw new Error("panel " + response.status);
				return response.text();
			})
			.then(function (html) {
				if (seq !== readerSeq) return;
				readerHost.innerHTML = html;
				const readerPane = readerHost.closest(".kb-reader-pane");
				if (readerPane) readerPane.scrollTop = 0;
				document.dispatchEvent(new CustomEvent("nodus:panel-loaded", { detail: { id: id, host: readerHost } }));
			})
			.catch(function () {
				if (seq !== readerSeq) return;
				window.location.href = "/kb/detail?id=" + encodeURIComponent(id);
			});
	}

	function setView(view) {
		if (view !== "split" && view !== "grid" && view !== "table") view = "split";
		workspace.setAttribute("data-kb-view", view);
		viewButtons.forEach(function (button) {
			const pressed = button.getAttribute("data-view-target") === view;
			button.setAttribute("aria-pressed", pressed ? "true" : "false");
		});
		try {
			localStorage.setItem("nodus-view", view);
		} catch (error) {
			void error;
		}
		applySort();
		applyFilter();
		if (view === "split" && isDesktop() && readerHost) {
			const visible = listItems().filter(function (node) {
				return !node.hidden;
			});
			if (visible.length) {
				const first = visible[0];
				const id = first.getAttribute("data-kb-open");
				const existing = readerHost.querySelector("[data-kb-id]");
				if (!existing || existing.getAttribute("data-kb-id") !== id) {
					markActive(id);
					if (isLocalItem(first) && typeof window.nodusOpenLocalEntry === "function") {
						currentId = id;
						window.nodusOpenLocalEntry(id, { mode: "reader", trigger: first });
					} else {
						loadReader(id);
					}
				}
			}
		}
	}

	/* ---- Filtre texte / état ---- */
	if (filterInput) {
		filterInput.addEventListener("input", applyFilter);
		filterInput.addEventListener("keydown", function (event) {
			if (event.key === "Escape") {
				filterInput.value = "";
				applyFilter();
			}
		});
	}
	if (clearBtn) {
		clearBtn.addEventListener("click", function () {
			if (!filterInput) return;
			filterInput.value = "";
			applyFilter();
			filterInput.focus();
		});
	}
	statusButtons.forEach(function (button) {
		button.addEventListener("click", function () {
			statusFilter = button.getAttribute("data-status-filter") || "all";
			statusButtons.forEach(function (other) {
				other.setAttribute("aria-pressed", other === button ? "true" : "false");
			});
			applyFilter();
		});
	});
	if (resetLink) {
		resetLink.addEventListener("click", function (event) {
			if (workspace.getAttribute("data-server-filter") === "1") return; // navigation native vers "/"
			event.preventDefault();
			if (filterInput) filterInput.value = "";
			statusFilter = "all";
			statusButtons.forEach(function (button) {
				button.setAttribute("aria-pressed", button.getAttribute("data-status-filter") === "all" ? "true" : "false");
			});
			applyFilter();
			if (filterInput) filterInput.focus();
		});
	}

	/* ---- Tri ---- */
	const SORT_MAP = {
		recent: { key: "modified", dir: "desc" },
		old: { key: "modified", dir: "asc" },
		id: { key: "id", dir: "asc" },
		module: { key: "module", dir: "asc" },
		title: { key: "title", dir: "asc" },
	};
	if (sortSelect) {
		sortSelect.addEventListener("change", function () {
			const mapped = SORT_MAP[sortSelect.value];
			if (mapped) sortState = { key: mapped.key, dir: mapped.dir };
			applySort();
		});
	}
	sortButtons.forEach(function (button) {
		button.addEventListener("click", function () {
			const key = button.getAttribute("data-sort-column");
			if (sortState.key === key) {
				sortState.dir = sortState.dir === "asc" ? "desc" : "asc";
			} else {
				sortState = { key: key, dir: key === "modified" ? "desc" : "asc" };
			}
			applySort();
		});
	});

	/* ---- Bascule de vue ---- */
	viewButtons.forEach(function (button) {
		button.addEventListener("click", function () {
			setView(button.getAttribute("data-view-target"));
		});
	});
	window.nodusSetView = setView;

	/* ---- Ouverture d'une fiche (lecteur split ou tiroir) ---- */
	function isLocalItem(node) {
		return node.hasAttribute("data-local-entry");
	}

	function openItem(node, event, explicitMode) {
		const id = node.getAttribute("data-kb-open");
		if (!id) return;
		const view = currentView();
		const splitReader = view === "split" && isDesktop();
		const link = node.matches && node.matches("a") ? node : node.querySelector("a[href]");
		if (!explicitMode && event && (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button > 0)) {
			return; // laisse le navigateur ouvrir un nouvel onglet
		}
		if (explicitMode !== "drawer" && splitReader) {
			if (event) event.preventDefault();
			markActive(id);
			if (isLocalItem(node) && typeof window.nodusOpenLocalEntry === "function") {
				currentId = id;
				window.nodusOpenLocalEntry(id, { mode: "reader", trigger: node });
				return;
			}
			loadReader(id);
			return;
		}
		if (event) event.preventDefault();
		const trigger = link || node;
		if (isLocalItem(node) && typeof window.nodusOpenLocalEntry === "function") {
			window.nodusOpenLocalEntry(id, { mode: "drawer", trigger: trigger });
			return;
		}
		if (window.nodusDrawer) {
			window.nodusDrawer.openId(id, trigger);
			return;
		}
		window.location.href = "/kb/detail?id=" + encodeURIComponent(id);
	}

	workspace.addEventListener("click", function (event) {
		const node = event.target.closest ? event.target.closest("[data-kb-open]") : null;
		if (!node || !workspace.contains(node)) return;
		openItem(node, event);
	});

	// Navigation interne du lecteur intégré : les wikilinks et fiches liées
	// rechargent le fragment dans le lecteur split sans quitter la page.
	if (readerHost) {
		readerHost.addEventListener("click", function (event) {
			const link = event.target.closest ? event.target.closest('a[href^="/kb/detail?id="]') : null;
			if (!link || !readerHost.contains(link)) return;
			if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) return;
			if (!(currentView() === "split" && isDesktop())) return;
			event.preventDefault();
			const href = link.getAttribute("href") || "";
			const nextId = decodeURIComponent(href.replace("/kb/detail?id=", ""));
			if (!nextId) return;
			loadReader(nextId);
		});
	}

	/* ---- Rafraîchissement (injection locale) ---- */
	window.nodusRefreshKB = function () {
		applySort();
		applyFilter();
		updateViewFromStorage();
	};
	window.grzFuzzyRefresh = window.nodusRefreshKB;

	function updateViewFromStorage() {
		let stored = null;
		try {
			stored = localStorage.getItem("nodus-view");
		} catch (error) {
			void error;
		}
		setView(stored === "grid" || stored === "table" ? stored : currentView());
	}

	/* ---- État initial ---- */
	let storedView = null;
	try {
		storedView = localStorage.getItem("nodus-view");
	} catch (error) {
		void error;
	}
	if (storedView === "grid" || storedView === "table") {
		setView(storedView);
	} else {
		workspace.setAttribute("data-kb-view", "split");
		viewButtons.forEach(function (button) {
			button.setAttribute("aria-pressed", button.getAttribute("data-view-target") === "split" ? "true" : "false");
		});
	}

	// Fiche initiale : celle rendue par le serveur dans le lecteur, sinon la
	// première fiche visible en split desktop.
	if (readerHost) {
		const serverPanel = readerHost.querySelector("[data-kb-id]");
		if (serverPanel) {
			currentId = serverPanel.getAttribute("data-kb-id") || "";
			if (currentId) markActive(currentId);
		} else if (currentView() === "split" && isDesktop()) {
			const first = listItems().filter(function (node) {
				return !node.hidden;
			})[0];
			if (first) {
				const id = first.getAttribute("data-kb-open");
				if (id && !isLocalItem(first)) {
					markActive(id);
					loadReader(id);
				}
			}
		}
	}

	applySort();
	applyFilter();
}

// Alias pour compatibilité avec l'ancien script local.
window.initKB = initKB;

export default { initKB };
