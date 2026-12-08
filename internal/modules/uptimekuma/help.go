package uptimekuma

import (
	"waylight/internal/modules"
	"waylight/internal/shared/kernel"
)

// WidgetHelp implements modules.Helpful (#678).
func (m *Module) WidgetHelp() []modules.WidgetHelp {
	return []modules.WidgetHelp{
		{
			Kind:  "uptimekuma",
			Shows: kernel.NewText("The monitors of Uptime Kuma and whether they are up or down."),
			SetUp: kernel.NewText("Choose Connect in the widget and enter the address of Uptime Kuma and an API key."),
			Docs:  "modules/uptimekuma/",
		},
	}
}
