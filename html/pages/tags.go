package pages

import (
	"net/url"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// tagBadges rend les tags d'une KB en texte nu cliquable vers /?tag=xxx
// (métadonnées sobres, aucune pilule encadrée).
func tagBadges(tags []string) gomponents.Node {
	var badges []gomponents.Node
	for i, tag := range tags {
		if i > 0 {
			badges = append(badges, Span(Class("meta-sep"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("·")))
		}
		badges = append(badges, A(Href("/?tag="+url.QueryEscape(tag)),
			Class("tag-link mono"),
			gomponents.Text(tag),
		))
	}
	return Span(Class("kb-tag-list"), gomponents.Group(badges))
}
