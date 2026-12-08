package reverseproxy

import (
	"waylight/internal/modules"
	"waylight/internal/shared/kernel"
)

// WidgetHelp implements modules.Helpful (#678).
func (m *Module) WidgetHelp() []modules.WidgetHelp {
	return []modules.WidgetHelp{
		{
			Kind:  "reverseproxy",
			Shows: kernel.NewText("The hosts and routers of Traefik and Nginx Proxy Manager, their errors and ending certificates."),
			SetUp: kernel.NewText("Choose Connect in the widget, pick the proxy and enter its address and sign-in."),
			Docs:  "modules/reverseproxy/",
		},
	}
}
