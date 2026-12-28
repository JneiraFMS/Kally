package elements

import (
	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// BoutonCustom : style Nord — primaire accent (encre g-ink) ou secondaire
// bordé (surface g-block).
func BoutonCustom(texte string, estPrimaire bool) gomponents.Node {
	if estPrimaire {
		return Button(
			Type("button"),
			Class("nord-btn-primary text-g-ink"),
			gomponents.Text(texte),
		)
	}
	return Button(
		Type("button"),
		Class("nord-btn-secondary"),
		gomponents.Text(texte),
	)
}

// BoutonSubmit : bouton d'envoi (accent Nord, encre g-ink).
func BoutonSubmit(texte string) gomponents.Node {
	return Button(
		Type("submit"),
		Class("nord-btn-primary text-g-ink"),
		gomponents.Text(texte),
	)
}
