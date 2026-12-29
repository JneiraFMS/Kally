/* ==========================================================================
   Nodus — Journal : composeur du jour (type segmenté, sélecteur multi-KB
   déployable avec recherche et cases à cocher) et filtres d'historique
   (recherche texte + type) sur la timeline groupée par date.
   ========================================================================== */

export function initJournal() {
	initComposer();
	initHistory();
}

function initComposer() {
	const form = document.querySelector("[data-journal-composer]");
	if (!form) return;

	const kindButtons = Array.prototype.slice.call(form.querySelectorAll("[data-journal-kind]"));
	const kindInput = form.querySelector("[data-journal-kind-input]");
	kindButtons.forEach(function (button) {
		button.addEventListener("click", function () {
			const kind = button.getAttribute("data-journal-kind") || "note";
			if (kindInput) kindInput.value = kind;
			kindButtons.forEach(function (other) {
				other.setAttribute("aria-pressed", other === button ? "true" : "false");
			});
		});
	});

	const multiselect = form.querySelector("[data-kb-multiselect]");
	if (multiselect) {
		const toggle = multiselect.querySelector("[data-kb-toggle]");
		const panel = multiselect.querySelector(".kb-select-panel");
		const search = multiselect.querySelector("[data-kb-search]");
		const valueLabel = multiselect.querySelector("[data-kb-select-value]");
		const empty = multiselect.querySelector(".kb-select-empty");
		const options = Array.prototype.slice.call(multiselect.querySelectorAll("[data-kb-option]"));
		const checkboxes = Array.prototype.slice.call(multiselect.querySelectorAll('input[name="kb"]'));

		function checkedValues() {
			return checkboxes.filter(function (box) {
				return box.checked;
			}).map(function (box) {
				return box.value;
			});
		}

		function syncLabel() {
			const selected = checkedValues();
			if (valueLabel) valueLabel.textContent = selected.length ? selected.join(", ") : "Aucune KB liée";
		}

		function setOpen(open) {
			if (!panel || !toggle) return;
			panel.hidden = !open;
			toggle.setAttribute("aria-expanded", open ? "true" : "false");
			if (open && search) search.focus();
		}

		if (toggle && panel) {
			toggle.addEventListener("click", function () {
				setOpen(panel.hidden);
			});
		}
		if (search) {
			search.addEventListener("input", function () {
				const query = search.value.trim().toLowerCase();
				let visible = 0;
				options.forEach(function (label) {
					const id = (label.getAttribute("data-kb-option") || "").toLowerCase();
					const show = !query || id.indexOf(query) !== -1;
					label.hidden = !show;
					if (show) visible++;
				});
				if (empty) empty.hidden = visible > 0;
			});
			search.addEventListener("keydown", function (event) {
				if (event.key === "Escape") {
					event.preventDefault();
					setOpen(false);
					if (toggle) toggle.focus();
				}
			});
		}
		checkboxes.forEach(function (box) {
			box.addEventListener("change", syncLabel);
		});
		document.addEventListener("click", function (event) {
			if (!multiselect.contains(event.target)) setOpen(false);
		});
		multiselect.addEventListener("keydown", function (event) {
			if (event.key === "Escape" && panel && !panel.hidden) {
				event.preventDefault();
				setOpen(false);
				if (toggle) toggle.focus();
			}
		});
		syncLabel();

		// Le premier ID coché est envoyé comme `kb` principal ; les suivants
		// sont ajoutés comme wikilinks [[ID]] dans le contenu (le modèle
		// journalier porte une KB liée explicite + les [[ID]] du markdown).
		form.addEventListener("submit", function () {
			const selected = checkedValues();
			if (selected.length <= 1) return;
			const content = form.querySelector('textarea[name="content"]');
			if (!content) return;
			let value = content.value;
			selected.slice(1).forEach(function (id) {
				const wiki = "[[" + id + "]]";
				if (value.indexOf(wiki) === -1) value += (value.endsWith("\n") || value === "" ? "" : " ") + wiki;
			});
			content.value = value;
		});
	}
}

function initHistory() {
	const timeline = document.getElementById("journal-timeline");
	if (!timeline) return;
	const filterInput = document.getElementById("journal-filter");
	const clearBtn = document.querySelector("[data-journal-filter-clear]");
	const countEl = document.getElementById("journal-count");
	const noResults = document.getElementById("journal-no-results");
	const kindButtons = Array.prototype.slice.call(document.querySelectorAll("[data-journal-kind-filter]"));
	const days = Array.prototype.slice.call(timeline.querySelectorAll("[data-journal-day]"));
	let kindFilter = "all";

	function apply() {
		const query = filterInput ? filterInput.value.trim().toLowerCase() : "";
		const tokens = query ? query.split(/\s+/) : [];
		let visibleDays = 0;
		days.forEach(function (day) {
			const haystack = (day.getAttribute("data-search") || "").toLowerCase();
			const textMatch = tokens.every(function (token) {
				return haystack.indexOf(token) !== -1;
			});
			const items = Array.prototype.slice.call(day.querySelectorAll("[data-journal-item]"));
			let anyItem = items.length === 0;
			items.forEach(function (item) {
				const show = kindFilter === "all" || item.getAttribute("data-journal-kind") === kindFilter;
				item.hidden = !show;
				if (show) anyItem = true;
			});
			const showDay = textMatch && anyItem;
			day.hidden = !showDay;
			if (showDay) visibleDays++;
		});
		if (countEl) countEl.textContent = visibleDays + (visibleDays > 1 ? " jours" : " jour");
		if (clearBtn) clearBtn.hidden = !(filterInput && filterInput.value !== "");
		if (noResults) noResults.hidden = !(visibleDays === 0 && (query !== "" || kindFilter !== "all"));
	}

	if (filterInput) {
		filterInput.addEventListener("input", apply);
		filterInput.addEventListener("keydown", function (event) {
			if (event.key === "Escape") {
				filterInput.value = "";
				apply();
			}
		});
	}
	if (clearBtn) {
		clearBtn.addEventListener("click", function () {
			if (filterInput) filterInput.value = "";
			apply();
			if (filterInput) filterInput.focus();
		});
	}
	kindButtons.forEach(function (button) {
		button.addEventListener("click", function () {
			kindFilter = button.getAttribute("data-journal-kind-filter") || "all";
			kindButtons.forEach(function (other) {
				other.setAttribute("aria-pressed", other === button ? "true" : "false");
			});
			apply();
		});
	});

	apply();
}

export default { initJournal };
