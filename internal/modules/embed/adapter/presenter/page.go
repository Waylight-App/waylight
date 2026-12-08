package presenter

import (
	"crypto/sha256"
	"encoding/base64"
	"html"
	"io"

	"waylight/internal/modules/embed/domain"
)

// sandbox lists what the framed page may do: run its scripts, keep its own
// origin (and so its own sign-in), send forms and open links in new tabs. It
// can neither navigate the dashboard nor start downloads or open dialogs.
const sandbox = "allow-scripts allow-same-origin allow-forms allow-popups allow-popups-to-escape-sandbox"

const style = "html,body{margin:0;height:100%;overflow:hidden}iframe{display:block;border:0;width:100%;height:100%}"

// Policy is the Content-Security-Policy of the frame document: it loads
// nothing but its own style and frames of the one origin, which also stops
// the framed page from navigating to Waylight or anywhere else.
func Policy(origin string) string {
	sum := sha256.Sum256([]byte(style))
	return "default-src 'none'; style-src 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'; " +
		"frame-src " + origin + "; base-uri 'none'; form-action 'none'; frame-ancestors 'self'; sandbox " + sandbox
}

// Page writes the frame document for a. It escapes by hand because
// html/template adds megabytes to the binary (ADR 0011); both values only
// appear in quoted attributes and element text.
func Page(w io.Writer, a domain.Address) error {
	url, origin := html.EscapeString(a.URL()), html.EscapeString(a.Origin())
	_, err := io.WriteString(w, `<!doctype html>
<html><head><meta charset="utf-8"><title>`+origin+`</title><style>`+style+`</style></head>
<body><iframe src="`+url+`" title="`+origin+`" sandbox="`+sandbox+`" allow="fullscreen" referrerpolicy="no-referrer"></iframe></body></html>
`)
	return err
}
