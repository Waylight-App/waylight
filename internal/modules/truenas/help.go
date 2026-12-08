package truenas

import (
	"waylight/internal/modules"
	"waylight/internal/shared/kernel"
)

// WidgetHelp implements modules.Helpful (#678).
func (m *Module) WidgetHelp() []modules.WidgetHelp {
	return []modules.WidgetHelp{
		{
			Kind:  "truenas",
			Shows: kernel.NewText("The storage pools of TrueNAS with their usage and state, and the active alerts."),
			SetUp: kernel.NewText("Choose Connect in the widget and enter the https address of TrueNAS, a user name and its API key."),
			Docs:  "modules/truenas/",
		},
	}
}
