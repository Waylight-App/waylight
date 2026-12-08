package usecase

// DemoEmbedConfig is the page the embed widget of the public demo shows.
const DemoEmbedConfig = `{"url":"https://www.openstreetmap.org/export/embed.html?bbox=13.35%2C52.50%2C13.43%2C52.53&layer=mapnik","title":"Map"}`

// localShowcaseConfigs configures the showcase widgets whose data the demo
// stores itself (to-dos, habits, countdowns, ...), keyed by widget kind.
var localShowcaseConfigs = map[string]string{
	"embed": DemoEmbedConfig}
