package presenter

import (
	"crypto/sha256"
	"encoding/base64"
	"html/template"
	"io"

	"waylight/internal/modules/embed/domain"
)

// sandbox lists what the framed page may do: run its scripts, keep its own
// origin (and so its own sign-in), send forms and open links in new tabs. It
// can neither navigate the dashboard nor start downloads or open dialogs.
const sandbox = "allow-scripts allow-same-origin allow-forms allow-popups allow-popups-to-escape-sandbox"

const style = "html,body{margin:0;height:100%;overflow:hidden}iframe{display:block;border:0;width:100%;height:100%}"

var page = template.Must(template.New("frame").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><title>{{.Origin}}</title><style>` + style + `</style></head>
<body><iframe src="{{.URL}}" title="{{.Origin}}" sandbox="` + sandbox + `" allow="fullscreen" referrerpolicy="no-referrer"></iframe></body></html>
`))

// Policy is the Content-Security-Policy of the frame document: it loads
// nothing but its own style and frames of the one origin, which also stops
// the framed page from navigating to Waylight or anywhere else.
func Policy(origin string) string {
	sum := sha256.Sum256([]byte(style))
	return "default-src 'none'; style-src 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'; " +
		"frame-src " + origin + "; base-uri 'none'; form-action 'none'; frame-ancestors 'self'; sandbox " + sandbox
}

// Page writes the frame document for a.
func Page(w io.Writer, a domain.Address) error {
	return page.Execute(w, struct{ URL, Origin string }{a.URL(), a.Origin()})
}
