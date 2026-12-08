package paperless

import (
	"waylight/internal/modules"
	"waylight/internal/shared/kernel"
)

// WidgetHelp implements modules.Helpful (#678).
func (m *Module) WidgetHelp() []modules.WidgetHelp {
	return []modules.WidgetHelp{
		{
			Kind:  "paperless",
			Shows: kernel.NewText("The documents in the inbox of Paperless-ngx. The search field finds documents too. Guests and kiosk displays see none."),
			SetUp: kernel.NewText("Choose Connect in the widget and enter the address of Paperless-ngx and an API token."),
			Docs:  "modules/paperless/",
		},
	}
}
