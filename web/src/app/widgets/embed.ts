import { t } from '../../shared/i18n';
import { lazy, type WidgetDefinition } from '../widgetKit';

/** The embedded web page widget (#990). */
export const widgets: WidgetDefinition[] = [
  {
    type: {
      kind: 'embed',
      autoHeight: false,
      category: 'information',
      keywords: ['iframe', 'embed', 'website', 'camera', 'map', 'webseite', 'einbetten', 'kamera', 'karte'],
      get title() {
        return t('widget.embed.title');
      },
      get description() {
        return t('widget.embed.description');
      },
      defaultSize: { w: 6, h: 6 },
    },
    icon: 'grid',
    view: lazy(
      () => import('../../features/embed/ui/EmbedWidget.svelte'),
      (config) => ({ config }),
    ),
    settings: lazy(
      () => import('../../features/embed/ui/EmbedSettings.svelte'),
      (config) => ({ config }),
    ),
  },
];
