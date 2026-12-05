package kernel

// Alert texts (#928): alerts reach push services and the timeline, which
// cannot translate on their own, so the server renders them. The sender
// builds a Text from an English template with NewAlertText, and the
// receivers call RenderAlertText with the language of the instance. Every
// template passed to NewAlertText must be a string literal with a German
// entry in germanAlerts; a test checks both.

import (
	"strings"
	"time"
)

// LanguageGerman is the language code of the German alert texts; every
// other code renders the English template.
const LanguageGerman = "de"

// alertDateSuffix marks a parameter that holds a date as 2006-01-02;
// RenderAlertText writes it in the date format of the language.
const alertDateSuffix = "Date"

// verbatimAlertTemplate carries text that is not translated, such as a to-do's
// title or an error message.
const verbatimAlertTemplate = "{text}"

// alertDateLayouts are the date formats per language.
var alertDateLayouts = map[string]string{
	LanguageGerman: "2.1.2006",
	"":             "Jan 2, 2006",
}

// NewAlertText returns a translatable alert text: template is English with {name}
// placeholders, params are name/value pairs. A parameter whose name ends in
// "Date" holds a date (2006-01-02).
func NewAlertText(template string, params ...string) Text {
	t := Text{Template: template}
	if len(params) > 0 {
		t.Params = make(map[string]string, len(params)/2)
		for i := 0; i+1 < len(params); i += 2 {
			t.Params[params[i]] = params[i+1]
		}
	}
	return t
}

// VerbatimText returns s as it is, in every language; an empty s is the
// zero Text, so an alert without a body stays without one.
func VerbatimText(s string) Text {
	if s == "" {
		return Text{}
	}
	return Text{Template: verbatimAlertTemplate, Params: map[string]string{"text": s}}
}

// AlertDate formats a date as the parameter value of a "…Date" placeholder.
func AlertDate(t time.Time) string { return t.Format(time.DateOnly) }

// RenderAlertText writes t in lang ("de" or English for anything else).
func RenderAlertText(t Text, lang string) string {
	template := t.Template
	if lang == LanguageGerman {
		if de, ok := germanAlerts[template]; ok {
			template = de
		}
	} else {
		lang = ""
	}
	if len(t.Params) == 0 {
		return template
	}
	pairs := make([]string, 0, 2*len(t.Params))
	for name, value := range t.Params {
		if strings.HasSuffix(name, alertDateSuffix) {
			if d, err := time.Parse(time.DateOnly, value); err == nil {
				value = d.Format(alertDateLayouts[lang])
			}
		}
		pairs = append(pairs, "{"+name+"}", value)
	}
	return strings.NewReplacer(pairs...).Replace(template)
}
