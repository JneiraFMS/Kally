package pages

import (
	"maragu.dev/gomponents"
)

// svgIcon rend une icône SVG décorative (aria-hidden) en trait currentColor.
func svgIcon(size int, paths ...string) gomponents.Node {
	attrs := []gomponents.Node{
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", "16"),
		gomponents.Attr("height", "16"),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("focusable", "false"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "1.8"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.Attr("stroke-linejoin", "round"),
	}
	if size > 0 {
		attrs[1] = gomponents.Attr("width", itoa(size))
		attrs[2] = gomponents.Attr("height", itoa(size))
	}
	for _, d := range paths {
		attrs = append(attrs, gomponents.El("path", gomponents.Attr("d", d)))
	}
	return gomponents.El("svg", attrs...)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func iconSearch(size int) gomponents.Node {
	return gomponents.El("svg",
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", itoa(size)),
		gomponents.Attr("height", itoa(size)),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("focusable", "false"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "1.8"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.El("circle", gomponents.Attr("cx", "11"), gomponents.Attr("cy", "11"), gomponents.Attr("r", "7")),
		gomponents.El("path", gomponents.Attr("d", "M20 20l-3.5-3.5")),
	)
}

func iconMenu(size int) gomponents.Node {
	return svgIcon(size, "M4 7h16", "M4 12h16", "M4 17h16")
}

func iconSun(size int) gomponents.Node {
	return gomponents.El("svg",
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", itoa(size)),
		gomponents.Attr("height", itoa(size)),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "1.8"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.El("circle", gomponents.Attr("cx", "12"), gomponents.Attr("cy", "12"), gomponents.Attr("r", "4")),
		gomponents.El("path", gomponents.Attr("d", "M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41")),
	)
}

func iconMoon(size int) gomponents.Node {
	return gomponents.El("svg",
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", itoa(size)),
		gomponents.Attr("height", itoa(size)),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "1.8"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.Attr("stroke-linejoin", "round"),
		gomponents.El("path", gomponents.Attr("d", "M21 12.8A8.5 8.5 0 1 1 11.2 3a6.5 6.5 0 0 0 9.8 9.8Z")),
	)
}

func iconClose(size int) gomponents.Node {
	return svgIcon(size, "M6 6l12 12", "M18 6L6 18")
}

func iconBook(size int) gomponents.Node {
	return svgIcon(size, "M4 5.5A2.5 2.5 0 0 1 6.5 3H20v15H6.5A2.5 2.5 0 0 0 4 20.5z", "M4 20.5A2.5 2.5 0 0 0 6.5 23H20v-5")
}

func iconGraph(size int) gomponents.Node {
	return gomponents.El("svg",
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", itoa(size)),
		gomponents.Attr("height", itoa(size)),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "1.8"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.El("circle", gomponents.Attr("cx", "6"), gomponents.Attr("cy", "6"), gomponents.Attr("r", "2.2")),
		gomponents.El("circle", gomponents.Attr("cx", "18"), gomponents.Attr("cy", "8"), gomponents.Attr("r", "2.2")),
		gomponents.El("circle", gomponents.Attr("cx", "11"), gomponents.Attr("cy", "18"), gomponents.Attr("r", "2.2")),
		gomponents.El("path", gomponents.Attr("d", "M8 7l8 0.8M7.2 8l2.8 8M16.8 9.6l-4.4 6.8")),
	)
}

func iconJournal(size int) gomponents.Node {
	return svgIcon(size, "M7 3v3M17 3v3M4 8h16M5 5h14a1 1 0 0 1 1 1v13a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V6a1 1 0 0 1 1-1z", "M8 12h8M8 16h5")
}

func iconCheat(size int) gomponents.Node {
	return svgIcon(size, "M4 5a1 1 0 0 1 1-1h14a1 1 0 0 1 1 1v14a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1z", "M4 9h16M9 9v11", "M12 13h5M12 16h3")
}

// iconHelp : pastille d'aide (point d'interrogation cerclé).
func iconHelp(size int) gomponents.Node {
	return svgIcon(size,
		"M4 12a8 8 0 1 0 16 0a8 8 0 1 0-16 0",
		"M9.5 9.2a2.6 2.6 0 1 1 3.7 2.5c-.7.4-1.2 1-1.2 1.8",
		"M12 16.8h.01",
	)
}

func iconTag(size int) gomponents.Node {
	return svgIcon(size, "M3 12V4a1 1 0 0 1 1-1h8l9 9-9 9z", "M7.5 7.5h.01")
}

func iconPlus(size int) gomponents.Node {
	return svgIcon(size, "M12 5v14M5 12h14")
}

func iconExternal(size int) gomponents.Node {
	return svgIcon(size, "M14 4h6v6", "M20 4l-9 9", "M18 13v6a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h6")
}

// logoNodus : monogramme N en réseau de nœuds, losange central accentué
// (currentColor pour le tracé, --accent pour le losange via classe CSS).
func logoNodus() gomponents.Node {
	corner := func(cx, cy string) gomponents.Node {
		return gomponents.El("circle",
			gomponents.Attr("cx", cx), gomponents.Attr("cy", cy), gomponents.Attr("r", "2.1"),
			gomponents.Attr("fill", "currentColor"),
		)
	}
	return gomponents.El("svg",
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", "28"),
		gomponents.Attr("height", "28"),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("class", "brand-logo"),
		gomponents.El("path",
			gomponents.Attr("d", "M5.5 18.5V5.5L18.5 18.5V5.5"),
			gomponents.Attr("stroke", "currentColor"),
			gomponents.Attr("stroke-width", "1.8"),
			gomponents.Attr("stroke-linecap", "round"),
			gomponents.Attr("stroke-linejoin", "round"),
			gomponents.Attr("opacity", "0.6"),
		),
		corner("5.5", "5.5"),
		corner("5.5", "18.5"),
		corner("18.5", "5.5"),
		corner("18.5", "18.5"),
		gomponents.El("path",
			gomponents.Attr("d", "M12 8.75L15.25 12L12 15.25L8.75 12Z"),
			gomponents.Attr("class", "brand-logo-diamond"),
		),
	)
}
