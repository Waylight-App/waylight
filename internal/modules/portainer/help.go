package portainer

import (
	"waylight/internal/modules"
	"waylight/internal/shared/kernel"
)

// WidgetHelp implements modules.Helpful (#678).
func (m *Module) WidgetHelp() []modules.WidgetHelp {
	return []modules.WidgetHelp{
		{
			Kind:  "portainer",
			Shows: kernel.NewText("The environments of Portainer and the state of their containers."),
			SetUp: kernel.NewText("Choose Connect in the widget and enter the address of Portainer and an access token."),
			Docs:  "modules/portainer/",
		},
	}
}
