package downloads

import (
	"waylight/internal/modules"
	"waylight/internal/shared/kernel"
)

// WidgetHelp implements modules.Helpful (#678).
func (m *Module) WidgetHelp() []modules.WidgetHelp {
	return []modules.WidgetHelp{
		{
			Kind:  "downloads",
			Shows: kernel.NewText("The download queue of qBittorrent and SABnzbd, with progress and speed."),
			SetUp: kernel.NewText("Choose Connect in the widget, pick the client and enter its address and password or key."),
			Docs:  "modules/downloads/",
		},
	}
}
