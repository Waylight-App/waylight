package embed

import (
	"waylight/internal/modules"
	"waylight/internal/shared/kernel"
)

// WidgetHelp implements modules.Helpful (#678).
func (m *Module) WidgetHelp() []modules.WidgetHelp {
	return []modules.WidgetHelp{
		{
			Kind:  "embed",
			Shows: kernel.NewText("Another web page inside the widget, such as a graph panel, a camera view or a map."),
			SetUp: kernel.NewText("Open the widget settings and enter the address of the page."),
			Docs:  "modules/embed/",
		},
	}
}
