/* ==========================================================================
   Nodus — Graphe SVG interactif : couches Tags / T-codes / Liens [[…]],
   recherche de nœud, zoom / pan souris, surlignage des voisins (les nœuds
   non connectés s'estompent à 20 %), inspecteur latéral et double-clic.
   ========================================================================== */

function el(tag, className, text) {
	const node = document.createElement(tag);
	if (className) node.className = className;
	if (text !== undefined && text !== null) node.textContent = text;
	return node;
}

const KIND_LABEL = { kb: "Fiche", tag: "Tag", tcode: "T-code" };

export function initGraph() {
	const svg = document.querySelector("[data-graph-svg]");
	if (!svg) return;
	const viewport = svg.querySelector("[data-graph-viewport]");
	const zoomLevel = document.getElementById("graph-zoom-level");
	const searchInput = document.getElementById("graph-search");
	const suggestions = document.getElementById("graph-suggestions");
	const nodeTitle = document.getElementById("graph-node-title");
	const nodeDetail = document.getElementById("graph-node-detail");
	const nodeAction = document.getElementById("graph-node-action");
	const neighborsBox = document.getElementById("graph-neighbors");
	const neighborList = document.getElementById("graph-neighbor-list");

	const nodes = Array.prototype.slice.call(svg.querySelectorAll(".kg-node"));
	const edges = Array.prototype.slice.call(svg.querySelectorAll("line[data-a]"));
	const nodeById = new Map();
	const adjacency = new Map();
	const edgesByNode = new Map();
	nodes.forEach(function (node) {
		const id = node.getAttribute("data-id");
		nodeById.set(id, node);
		adjacency.set(id, new Set());
		edgesByNode.set(id, []);
	});
	edges.forEach(function (edge) {
		const a = edge.getAttribute("data-a");
		const b = edge.getAttribute("data-b");
		if (adjacency.has(a)) adjacency.get(a).add(b);
		if (adjacency.has(b)) adjacency.get(b).add(a);
		if (edgesByNode.has(a)) edgesByNode.get(a).push(edge);
		if (edgesByNode.has(b)) edgesByNode.get(b).push(edge);
	});

	const layers = { tag: true, tcode: true, link: true };
	let selectedId = "";
	let hoverId = "";
	let tx = 0;
	let ty = 0;
	let scale = 1;

	function numberAttr(element, name, fallback) {
		const value = parseFloat(element.getAttribute(name));
		return Number.isFinite(value) ? value : fallback;
	}

	function nodePoint(node) {
		const circle = node.querySelector("circle");
		if (!circle) return { x: 500, y: 500 };
		return {
			x: numberAttr(circle, "cx", 500),
			y: numberAttr(circle, "cy", 500),
		};
	}

	function labelYFor(kind, y) {
		if (kind === "kb") return y > 500 ? y + 40 : y - 24;
		return y > 500 ? y + 30 : y - 18;
	}

	/* Déplacement manuel d'un nœud : marqueur, forme, libellé et arêtes
	   incidentes suivent en direct (mêmes règles que le rendu serveur). */
	function setNodePosition(node, x, y) {
		const circle = node.querySelector("circle");
		if (!circle) return;
		const dx = x - numberAttr(circle, "cx", 500);
		const dy = y - numberAttr(circle, "cy", 500);
		Array.prototype.slice.call(node.querySelectorAll("circle")).forEach(function (marker) {
			marker.setAttribute("cx", x.toFixed(1));
			marker.setAttribute("cy", y.toFixed(1));
		});
		const polygon = node.querySelector("polygon");
		if (polygon) {
			const shifted = (polygon.getAttribute("points") || "").trim().split(/\s+/).map(function (pair) {
				const parts = pair.split(",");
				const px = parseFloat(parts[0]) + dx;
				const py = parseFloat(parts[1]) + dy;
				return px.toFixed(1) + "," + py.toFixed(1);
			}).join(" ");
			polygon.setAttribute("points", shifted);
		}
		const rect = node.querySelector("rect");
		if (rect) {
			rect.setAttribute("x", (numberAttr(rect, "x", 500) + dx).toFixed(1));
			rect.setAttribute("y", (numberAttr(rect, "y", 500) + dy).toFixed(1));
		}
		const label = node.querySelector(".kg-label");
		if (label) {
			label.setAttribute("x", x.toFixed(1));
			label.setAttribute("y", labelYFor(node.getAttribute("data-node-kind"), y).toFixed(1));
		}
	}

	function updateIncidentEdges(id) {
		const list = edgesByNode.get(id) || [];
		list.forEach(function (edge) {
			const aNode = nodeById.get(edge.getAttribute("data-a"));
			const bNode = nodeById.get(edge.getAttribute("data-b"));
			if (!aNode || !bNode) return;
			const a = nodePoint(aNode);
			const b = nodePoint(bNode);
			edge.setAttribute("x1", a.x.toFixed(1));
			edge.setAttribute("y1", a.y.toFixed(1));
			edge.setAttribute("x2", b.x.toFixed(1));
			edge.setAttribute("y2", b.y.toFixed(1));
		});
	}

	function graphPointFromEvent(event) {
		if (!viewport || !viewport.getScreenCTM || !svg.createSVGPoint) return null;
		const ctm = viewport.getScreenCTM();
		if (!ctm) return null;
		const point = svg.createSVGPoint();
		point.x = event.clientX;
		point.y = event.clientY;
		const located = point.matrixTransform(ctm.inverse());
		return { x: located.x, y: located.y };
	}

	/* ---- Transformations (zoom / pan) ---- */
	function applyTransform() {
		if (viewport) {
			viewport.setAttribute(
				"transform",
				"translate(" + tx + " " + ty + ") translate(500 500) scale(" + scale + ") translate(-500 -500)"
			);
		}
		svg.setAttribute("data-graph-zoom-level", scale < 1.15 ? "far" : "near");
		if (zoomLevel) zoomLevel.textContent = Math.round(scale * 100) + " %";
	}

	function setScale(next) {
		scale = Math.min(3, Math.max(0.5, Math.round(next * 100) / 100));
		applyTransform();
	}

	Array.prototype.slice.call(document.querySelectorAll("[data-graph-zoom]")).forEach(function (button) {
		button.addEventListener("click", function () {
			const action = button.getAttribute("data-graph-zoom");
			if (action === "in") setScale(scale + 0.25);
			else if (action === "out") setScale(scale - 0.25);
			else {
				tx = 0;
				ty = 0;
				scale = 1;
				applyTransform();
			}
		});
	});

	svg.addEventListener("wheel", function (event) {
		event.preventDefault();
		const factor = event.deltaY < 0 ? 1.1 : 0.9;
		setScale(scale * factor);
	}, { passive: false });

	let panPointer = null;
	let panStart = null;
	let panMoved = false;
	let dragNode = null;
	let dragPointer = null;
	let dragStart = null;
	let dragMoved = false;
	let suppressClick = false;

	svg.addEventListener("pointerdown", function (event) {
		if (event.button !== 0 && event.pointerType === "mouse") return;
		const node = event.target.closest ? event.target.closest(".kg-node") : null;
		if (node && event.pointerType !== "touch") {
			const located = graphPointFromEvent(event);
			if (!located) return;
			const point = nodePoint(node);
			dragNode = node;
			dragPointer = event.pointerId;
			dragStart = {
				cx: event.clientX,
				cy: event.clientY,
				gx: located.x,
				gy: located.y,
				nx: point.x,
				ny: point.y,
			};
			dragMoved = false;
			try {
				svg.setPointerCapture(event.pointerId);
			} catch (error) {
				void error;
			}
			return;
		}
		panPointer = event.pointerId;
		panStart = { x: event.clientX, y: event.clientY, tx: tx, ty: ty };
		panMoved = false;
		try {
			svg.setPointerCapture(event.pointerId);
		} catch (error) {
			void error;
		}
	});
	svg.addEventListener("pointermove", function (event) {
		if (dragNode && dragPointer === event.pointerId && dragStart) {
			if (!dragMoved && Math.abs(event.clientX - dragStart.cx) + Math.abs(event.clientY - dragStart.cy) < 4) return;
			const located = graphPointFromEvent(event);
			if (!located) return;
			dragMoved = true;
			suppressClick = true;
			svg.classList.add("is-dragging-node");
			dragNode.classList.add("kg-dragging");
			const x = Math.min(968, Math.max(32, dragStart.nx + (located.x - dragStart.gx)));
			const y = Math.min(968, Math.max(32, dragStart.ny + (located.y - dragStart.gy)));
			setNodePosition(dragNode, x, y);
			updateIncidentEdges(dragNode.getAttribute("data-id"));
			return;
		}
		if (panPointer !== event.pointerId || !panStart) return;
		const dx = event.clientX - panStart.x;
		const dy = event.clientY - panStart.y;
		if (!panMoved && Math.abs(dx) + Math.abs(dy) < 4) return;
		panMoved = true;
		svg.classList.add("is-panning");
		const rect = svg.getBoundingClientRect();
		const unit = rect.width > 0 ? 1000 / rect.width : 1;
		tx = panStart.tx + dx * unit;
		ty = panStart.ty + dy * unit;
		applyTransform();
	});
	function endPointer(event) {
		if (dragNode && dragPointer === event.pointerId) {
			try {
				svg.releasePointerCapture(event.pointerId);
			} catch (error) {
				void error;
			}
			svg.classList.remove("is-dragging-node");
			dragNode.classList.remove("kg-dragging");
			const movedNode = dragMoved;
			dragNode = null;
			dragPointer = null;
			dragStart = null;
			dragMoved = false;
			if (movedNode) {
				window.setTimeout(function () {
					suppressClick = false;
				}, 0);
			} else {
				suppressClick = false;
			}
			return;
		}
		if (panPointer !== event.pointerId) return;
		try {
			svg.releasePointerCapture(event.pointerId);
		} catch (error) {
			void error;
		}
		svg.classList.remove("is-panning");
		panPointer = null;
		panStart = null;
		window.setTimeout(function () {
			panMoved = false;
		}, 0);
	}
	svg.addEventListener("pointerup", endPointer);
	svg.addEventListener("pointercancel", endPointer);
	svg.addEventListener("dragstart", function (event) {
		event.preventDefault();
	});

	/* ---- Couches ---- */
	function applyLayers() {
		nodes.forEach(function (node) {
			const kind = node.getAttribute("data-node-kind");
			let hidden = false;
			if (kind === "tag" && !layers.tag) hidden = true;
			if (kind === "tcode" && !layers.tcode) hidden = true;
			node.classList.toggle("kg-hidden", hidden);
		});
		edges.forEach(function (edge) {
			const kind = edge.getAttribute("data-edge-kind");
			const hidden = (kind === "tag" && !layers.tag) ||
				(kind === "tcode" && !layers.tcode) ||
				(kind === "link" && !layers.link);
			edge.classList.toggle("kg-hidden", hidden);
		});
		if (selectedId && nodeById.has(selectedId) && nodeById.get(selectedId).classList.contains("kg-hidden")) {
			selectNode("");
		}
		if (hoverId && nodeById.has(hoverId) && nodeById.get(hoverId).classList.contains("kg-hidden")) {
			hoverId = "";
			applyHighlight();
		}
	}

	Array.prototype.slice.call(document.querySelectorAll("[data-graph-layer]")).forEach(function (button) {
		button.addEventListener("click", function () {
			const layer = button.getAttribute("data-graph-layer");
			if (!(layer in layers)) return;
			layers[layer] = !layers[layer];
			button.setAttribute("aria-pressed", layers[layer] ? "true" : "false");
			applyLayers();
		});
	});

	/* ---- Surlignage & inspecteur ---- */
	function applyHighlight() {
		const active = hoverId || selectedId;
		svg.classList.toggle("has-active", Boolean(active));
		const connected = active ? adjacency.get(active) : null;
		nodes.forEach(function (node) {
			const id = node.getAttribute("data-id");
			const isActive = id === active;
			node.classList.toggle("kg-hot-node", isActive);
			node.classList.toggle("kg-dim", Boolean(active) && !isActive && !(connected && connected.has(id)));
			node.classList.toggle("kg-selected", id === selectedId);
		});
		edges.forEach(function (edge) {
			const a = edge.getAttribute("data-a");
			const b = edge.getAttribute("data-b");
			const hot = Boolean(active) && (a === active || b === active);
			edge.classList.toggle("kg-hot", hot);
			edge.classList.toggle("kg-dim", Boolean(active) && !hot);
		});
	}

	function resetInspector() {
		if (nodeTitle) nodeTitle.textContent = "Aucun nœud sélectionné";
		if (nodeDetail) nodeDetail.textContent = "Survolez ou sélectionnez un nœud pour afficher son détail.";
		if (nodeAction) {
			nodeAction.hidden = true;
			nodeAction.setAttribute("href", "#");
		}
		if (neighborsBox) neighborsBox.hidden = true;
		if (neighborList) neighborList.replaceChildren();
	}

	function showInspector(id) {
		const node = nodeById.get(id);
		if (!node) {
			resetInspector();
			return;
		}
		const kind = node.getAttribute("data-node-kind");
		const label = node.getAttribute("data-label") || id;
		if (nodeTitle) nodeTitle.textContent = label;
		if (nodeDetail) nodeDetail.textContent = node.getAttribute("data-detail") || "";
		if (nodeAction) {
			const href = node.getAttribute("data-action-href") || "";
			nodeAction.setAttribute("href", href);
			nodeAction.textContent = node.getAttribute("data-action-label") || "Ouvrir";
			nodeAction.hidden = !href;
		}
		const neighbors = Array.from(adjacency.get(id) || []).filter(function (other) {
			const otherNode = nodeById.get(other);
			return otherNode && !otherNode.classList.contains("kg-hidden");
		});
		if (neighborList) neighborList.replaceChildren();
		if (neighborsBox) neighborsBox.hidden = neighbors.length === 0;
		neighbors.forEach(function (otherId) {
			const otherNode = nodeById.get(otherId);
			if (!otherNode || !neighborList) return;
			const li = document.createElement("li");
			const link = el("a", "neighbor-item");
			link.href = otherNode.getAttribute("data-action-href") || "#";
			link.appendChild(el("span", "mono", otherNode.getAttribute("data-label") || otherId));
			link.appendChild(el("span", "neighbor-kind", KIND_LABEL[otherNode.getAttribute("data-node-kind")] || kind));
			link.addEventListener("click", function (event) {
				if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) return;
				event.preventDefault();
				selectNode(otherId);
			});
			li.appendChild(link);
			neighborList.appendChild(li);
		});
	}

	function selectNode(id) {
		selectedId = id || "";
		if (id) showInspector(id);
		else resetInspector();
		applyHighlight();
	}

	function locateNode(id) {
		const node = nodeById.get(id);
		if (!node) return;
		selectNode(id);
		if (node.classList.contains("kg-hidden")) return;
		const point = nodePoint(node);
		scale = Math.max(scale, 1.15);
		tx = -scale * (point.x - 500);
		ty = -scale * (point.y - 500);
		applyTransform();
	}

	/* ---- Événements nœuds ---- */
	nodes.forEach(function (node) {
		const id = node.getAttribute("data-id");
		const kind = node.getAttribute("data-node-kind");
		node.addEventListener("mouseenter", function () {
			hoverId = id;
			applyHighlight();
			showInspector(id);
		});
		node.addEventListener("mouseleave", function () {
			if (hoverId === id) hoverId = "";
			applyHighlight();
			if (selectedId) showInspector(selectedId);
			else resetInspector();
		});
		node.addEventListener("focus", function () {
			hoverId = id;
			applyHighlight();
			showInspector(id);
		});
		node.addEventListener("blur", function () {
			if (hoverId === id) hoverId = "";
			applyHighlight();
			if (selectedId) showInspector(selectedId);
			else resetInspector();
		});
		if (kind === "tag" || kind === "tcode") {
			node.addEventListener("keydown", function (event) {
				if (event.key === "Enter" || event.key === " ") {
					event.preventDefault();
					selectNode(id);
				}
			});
		}
	});

	svg.addEventListener("click", function (event) {
		if (panMoved || suppressClick) return;
		const node = event.target.closest ? event.target.closest(".kg-node") : null;
		if (!node) return;
		const id = node.getAttribute("data-id");
		const kind = node.getAttribute("data-node-kind");
		if (event.detail === 0 && kind === "kb") return; // clavier : navigation native du lien
		event.preventDefault();
		selectNode(id);
	});

	svg.addEventListener("dblclick", function (event) {
		const node = event.target.closest ? event.target.closest(".kg-node") : null;
		if (!node) return;
		event.preventDefault();
		const href = node.getAttribute("data-action-href");
		if (href) window.location.href = href;
	});

	/* ---- Recherche de nœud ---- */
	function hideSuggestions() {
		if (!suggestions) return;
		suggestions.hidden = true;
		suggestions.replaceChildren();
		if (searchInput) searchInput.setAttribute("aria-expanded", "false");
	}

	function chooseSuggestion(id) {
		if (searchInput) searchInput.value = (nodeById.get(id) || { getAttribute: function () { return ""; } }).getAttribute("data-label") || id;
		hideSuggestions();
		locateNode(id);
	}

	function renderSuggestions() {
		if (!searchInput || !suggestions) return;
		const query = searchInput.value.trim().toLowerCase();
		suggestions.replaceChildren();
		if (!query) {
			hideSuggestions();
			return;
		}
		const matches = nodes.filter(function (node) {
			if (node.classList.contains("kg-hidden")) return false;
			const label = (node.getAttribute("data-label") || "").toLowerCase();
			const id = (node.getAttribute("data-id") || "").toLowerCase();
			return label.indexOf(query) !== -1 || id.indexOf(query) !== -1;
		}).slice(0, 12);
		if (!matches.length) {
			const empty = el("div", "palette-empty", "Aucun nœud correspondant.");
			suggestions.appendChild(empty);
		}
		matches.forEach(function (node) {
			const id = node.getAttribute("data-id");
			const button = el("button", "graph-suggestion");
			button.type = "button";
			button.setAttribute("role", "option");
			button.appendChild(el("span", "mono", node.getAttribute("data-label") || id));
			button.appendChild(el("span", "graph-suggestion-kind", KIND_LABEL[node.getAttribute("data-node-kind")] || ""));
			button.addEventListener("click", function () {
				chooseSuggestion(id);
			});
			suggestions.appendChild(button);
		});
		suggestions.hidden = false;
		searchInput.setAttribute("aria-expanded", "true");
	}

	if (searchInput && suggestions) {
		searchInput.addEventListener("input", renderSuggestions);
		searchInput.addEventListener("keydown", function (event) {
			if (event.key === "Enter") {
				const first = suggestions.querySelector(".graph-suggestion");
				if (first) {
					event.preventDefault();
					first.click();
				}
			} else if (event.key === "Escape") {
				event.preventDefault();
				hideSuggestions();
			}
		});
		document.addEventListener("click", function (event) {
			if (!event.target.closest || !event.target.closest(".graph-search-box")) hideSuggestions();
		});
	}

	document.addEventListener("keydown", function (event) {
		if (event.key === "Escape" && selectedId && !(window.nodusDrawer && window.nodusDrawer.isOpen && window.nodusDrawer.isOpen())) {
			selectNode("");
		}
	});

	/* ---- État initial ---- */
	applyTransform();
	applyLayers();
	const params = new URLSearchParams(window.location.search);
	const focusId = params.get("node");
	if (focusId) {
		const target = nodeById.has(focusId) ? focusId : Array.from(nodeById.values()).filter(function (node) {
			return node.getAttribute("data-label") === focusId;
		}).map(function (node) { return node.getAttribute("data-id"); })[0];
		if (target) locateNode(target);
	}
}

export default { initGraph };
