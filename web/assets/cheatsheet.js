/* ==========================================================================
   Nodus — Aide-mémoire SAP : onglets par catégorie et recherche instantanée
   filtrant toutes les lignes en direct. La copie des codes de la 1re colonne
   est déléguée à app.js ([data-copy-code]).
   ========================================================================== */

export function initCheatSheet() {
	const search = document.getElementById("cheat-search");
	const countEl = document.getElementById("cheat-count");
	const tabs = Array.prototype.slice.call(document.querySelectorAll("[data-cheat-tab]"));
	const panels = Array.prototype.slice.call(document.querySelectorAll("[data-cheat-panel]"));
	if (!panels.length) return;

	function activateTab(id) {
		tabs.forEach(function (tab) {
			const active = tab.getAttribute("data-cheat-tab") === id;
			tab.setAttribute("aria-pressed", active ? "true" : "false");
			tab.setAttribute("aria-selected", active ? "true" : "false");
		});
		panels.forEach(function (panel) {
			panel.hidden = panel.getAttribute("data-cheat-panel") !== id;
		});
		applySearch();
	}

	function applySearch() {
		const query = search ? search.value.trim().toLowerCase() : "";
		const tokens = query ? query.split(/\s+/) : [];
		let totalVisible = 0;

		panels.forEach(function (panel) {
			let visibleInPanel = 0;
			Array.prototype.slice.call(panel.querySelectorAll(".cheat-section")).forEach(function (section) {
				let visibleInSection = 0;
				Array.prototype.slice.call(section.querySelectorAll(".cheat-table tbody tr")).forEach(function (row) {
					const text = (row.textContent || "").toLowerCase();
					const show = tokens.every(function (token) {
						return text.indexOf(token) !== -1;
					});
					row.hidden = !show;
					if (show) {
						visibleInSection++;
						visibleInPanel++;
					}
				});
				Array.prototype.slice.call(section.querySelectorAll(".cheat-block")).forEach(function (block) {
					const rows = Array.prototype.slice.call(block.querySelectorAll("tbody tr"));
					const any = rows.some(function (row) {
						return !row.hidden;
					});
					block.hidden = !any;
				});
				section.hidden = visibleInSection === 0;
			});
			const empty = panel.querySelector(".cheat-empty");
			const active = !panel.hidden;
			if (empty) empty.hidden = !(active && visibleInPanel === 0);
			if (!query) {
				// Sans recherche, toutes les lignes des catégories sont visibles.
				Array.prototype.slice.call(panel.querySelectorAll(".cheat-section, .cheat-block, .cheat-table tbody tr")).forEach(function (node) {
					node.hidden = node.classList.contains("cheat-panel") ? node.hidden : false;
				});
			}
			totalVisible += visibleInPanel;
		});

		if (countEl) {
			countEl.textContent = totalVisible + (totalVisible > 1 ? " lignes" : " ligne");
		}
	}

	tabs.forEach(function (tab) {
		tab.addEventListener("click", function () {
			activateTab(tab.getAttribute("data-cheat-tab"));
		});
	});
	if (search) {
		search.addEventListener("input", applySearch);
		search.addEventListener("keydown", function (event) {
			if (event.key === "Escape") {
				search.value = "";
				applySearch();
			}
		});
	}

	// État initial : premier onglet actif, recherche vide.
	const initial = tabs.filter(function (tab) {
		return tab.getAttribute("aria-pressed") === "true";
	})[0] || tabs[0];
	if (initial) activateTab(initial.getAttribute("data-cheat-tab"));
	else applySearch();
}

export default { initCheatSheet };
